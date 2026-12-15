package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/sreenivas-sadhu-prabhakara/tesda-utpras-program-registration/internal/utpras"
)

// maxBodyBytes caps every request body. A loaded TR with a long tools list is
// well inside this.
const maxBodyBytes = 4 << 20 // 4 MiB

// Server wires the local web interface and the JSON API over one Store.
// Everything is same-origin: the interface is served from the binary and talks
// to /api on the same loopback address. There is no other origin involved and
// no outbound request of any kind.
type Server struct {
	store *Store
	ui    fs.FS
	files fs.FS
	mux   *http.ServeMux
}

// NewServer builds the router. files carries the repository's own trdata folder
// so the interface can hand the registrar the blank TR template without them
// needing the source tree.
func NewServer(store *Store, ui fs.FS, files fs.FS) *Server {
	s := &Server{store: store, ui: ui, files: files, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// A local tool still sets the headers that stop a stray page in another
	// tab from reading somebody's trainer records.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.Handle("GET /", http.FileServerFS(s.ui))

	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/report", s.handleReport)
	s.mux.HandleFunc("GET /api/bundle.txt", s.handleBundle)
	s.mux.HandleFunc("GET /api/tr-template.json", s.handleTemplate)

	s.mux.HandleFunc("PUT /api/centre", s.handlePutCentre)
	s.mux.HandleFunc("PUT /api/programme", s.handlePutProgramme)
	s.mux.HandleFunc("POST /api/tr", s.handleLoadTR)
	s.mux.HandleFunc("PUT /api/tr/confirm", s.handleConfirmTR)
	s.mux.HandleFunc("PUT /api/trainer", s.handlePutTrainer)
	s.mux.HandleFunc("DELETE /api/trainer", s.handleDeleteTrainer)
	s.mux.HandleFunc("PUT /api/onhand", s.handlePutOnHand)
	s.mux.HandleFunc("PUT /api/packet", s.handlePutPacketItem)
	s.mux.HandleFunc("DELETE /api/packet", s.handleDeletePacketItem)
	s.mux.HandleFunc("PUT /api/packet/confirm", s.handleConfirmPacket)
}

// ---------- reads ----------

type stateResponse struct {
	Today    utpras.Date         `json:"today"`
	DataFile string              `json:"dataFile"`
	Centre   utpras.Centre       `json:"centre"`
	Prog     utpras.Programme    `json:"programme"`
	TR       utpras.TR           `json:"tr"`
	TRStamp  string              `json:"trStamp"`
	Trainers []utpras.Trainer    `json:"trainers"`
	OnHand   []utpras.OnHand     `json:"onHand"`
	Packet   []utpras.PacketItem `json:"packet"`
	Layout   []utpras.Folder     `json:"layout"`
	Notice   string              `json:"layoutNotice"`
	Confirm  confirmationState   `json:"confirmations"`
	Hours    hoursState          `json:"hours"`
}

type confirmationState struct {
	TR       bool        `json:"tr"`
	TRBy     string      `json:"trBy"`
	TROn     utpras.Date `json:"trOn"`
	Packet   bool        `json:"packet"`
	PacketBy string      `json:"packetBy"`
	PacketOn utpras.Date `json:"packetOn"`
}

type hoursState struct {
	Total   int `json:"total"`
	Missing int `json:"missing"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	out := stateResponse{
		Today:    utpras.Today(),
		DataFile: s.store.Path(),
		Layout:   utpras.BundleLayout(),
		Notice:   utpras.BundleLayoutNotice,
		Trainers: []utpras.Trainer{},
		OnHand:   []utpras.OnHand{},
		Packet:   []utpras.PacketItem{},
	}
	s.store.Read(func(register *utpras.Register) {
		out.Centre = register.Centre
		out.Prog = register.Programme
		out.TR = register.TR
		out.TRStamp = register.TR.Stamp()
		out.Trainers = append(out.Trainers, register.Trainers...)
		out.OnHand = append(out.OnHand, register.OnHand...)
		out.Packet = append(out.Packet, register.Packet...)
		out.Confirm = confirmationState{
			TR: register.TR.Confirmed, TRBy: register.TR.ConfirmedBy, TROn: register.TR.ConfirmedOn,
			Packet: register.PacketConfirmed, PacketBy: register.PacketConfirmedBy, PacketOn: register.PacketConfirmedOn,
		}
		out.Hours.Total, out.Hours.Missing = register.TR.TotalHours()
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var report utpras.Report
	s.store.Read(func(register *utpras.Register) { report = register.Check(asOf) })
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleBundle(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// The filename carries no centre or trainer name.
	w.Header().Set("Content-Disposition", `attachment; filename="utpras-bundle-manifest.txt"`)
	// The status line goes out with the first byte, so a write that fails
	// part-way can only stop. Nothing is lost: the manifest does not touch the
	// data file and the registrar simply downloads it again.
	s.store.Read(func(register *utpras.Register) {
		_ = utpras.WriteManifest(w, register, register.Check(asOf))
	})
}

func (s *Server) handleTemplate(w http.ResponseWriter, r *http.Request) {
	raw, err := fs.ReadFile(s.files, "trdata/TEMPLATE-training-regulation.json")
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("the blank TR template is missing from this build: %w", err))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="TEMPLATE-training-regulation.json"`)
	_, _ = w.Write(raw)
}

// ---------- writes ----------

func (s *Server) handlePutCentre(w http.ResponseWriter, r *http.Request) {
	var in utpras.Centre
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *utpras.Register) error {
		register.Centre = in
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handlePutProgramme(w http.ResponseWriter, r *http.Request) {
	var in utpras.Programme
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if in.ClassSize < 0 || in.ClassSize > 10000 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("%d is not a number of trainees per class", in.ClassSize))
		return
	}
	if err := s.store.Write(func(register *utpras.Register) error {
		register.Programme = in
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handleLoadTR(w http.ResponseWriter, r *http.Request) {
	var in utpras.TR
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *utpras.Register) error {
		return register.LoadTR(in)
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

type confirmRequest struct {
	Confirmed bool        `json:"confirmed"`
	By        string      `json:"by"`
	On        utpras.Date `json:"on"`
}

func (s *Server) handleConfirmTR(w http.ResponseWriter, r *http.Request) {
	in, err := readConfirm(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *utpras.Register) error {
		return register.ConfirmTR(in.Confirmed, in.By, in.On)
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handleConfirmPacket(w http.ResponseWriter, r *http.Request) {
	in, err := readConfirm(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *utpras.Register) error {
		return register.ConfirmPacket(in.Confirmed, in.By, in.On)
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func readConfirm(r *http.Request) (confirmRequest, error) {
	var in confirmRequest
	if err := decodeBody(r, &in); err != nil {
		return confirmRequest{}, err
	}
	if in.Confirmed && in.On.Zero() {
		in.On = utpras.Today()
	}
	return in, nil
}

func (s *Server) handlePutTrainer(w http.ResponseWriter, r *http.Request) {
	var in utpras.Trainer
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved utpras.Trainer
	if err := s.store.Write(func(register *utpras.Register) error {
		var err error
		saved, err = register.PutTrainer(in)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteTrainer(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if err := s.store.Write(func(register *utpras.Register) error {
		if !register.RemoveTrainer(id) {
			return fmt.Errorf("no trainer %q is on this programme's register", id)
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": id})
}

func (s *Server) handlePutOnHand(w http.ResponseWriter, r *http.Request) {
	var in utpras.OnHand
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved utpras.OnHand
	if err := s.store.Write(func(register *utpras.Register) error {
		var err error
		saved, err = register.PutOnHand(in)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handlePutPacketItem(w http.ResponseWriter, r *http.Request) {
	var in utpras.PacketItem
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved utpras.PacketItem
	if err := s.store.Write(func(register *utpras.Register) error {
		var err error
		saved, err = register.PutPacketItem(in)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeletePacketItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if err := s.store.Write(func(register *utpras.Register) error {
		if !register.RemovePacketItem(id) {
			return fmt.Errorf("no document %q is on the list", id)
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": id})
}

// ---------- plumbing ----------

// asOfParam reads the day being asked about. The interface normally leaves it
// off and gets today, but it can be set to look ahead — "will this trainer's
// certificate still cover us in March?" — or back.
func asOfParam(r *http.Request) (utpras.Date, error) {
	raw := r.URL.Query().Get("asOf")
	if strings.TrimSpace(raw) == "" {
		return utpras.Today(), nil
	}
	parsed, err := utpras.ParseDate(raw)
	if err != nil {
		return utpras.Date{}, err
	}
	if parsed.Zero() {
		return utpras.Today(), nil
	}
	return parsed, nil
}

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
