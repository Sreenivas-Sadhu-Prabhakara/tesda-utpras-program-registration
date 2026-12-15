package utpras

import (
	"errors"
	"fmt"
	"strings"
)

// Register is everything one training centre has recorded for one programme it
// means to register: the centre, the programme it is applying for, the Training
// Regulation data it loaded, the trainers it has, the tools and equipment it
// counted, and the documents it has gathered.
//
// Nothing here is a finding about TESDA's requirements. It is the centre's own
// record, and the engine in gaps.go reports it against the TR lines the centre
// loaded, naming the line every time.
type Register struct {
	Centre    Centre       `json:"centre"`
	Programme Programme    `json:"programme"`
	TR        TR           `json:"tr"`
	Trainers  []Trainer    `json:"trainers"`
	OnHand    []OnHand     `json:"onHand"`
	Packet    []PacketItem `json:"packet"`

	// PacketConfirmed is set by the registrar once they have checked the
	// document list below against the list their own TESDA office is asking
	// for today. Until then the bundle manifest is stamped DRAFT, because
	// the starting list is this tool's own working list and nothing else.
	PacketConfirmed   bool   `json:"packetConfirmed"`
	PacketConfirmedBy string `json:"packetConfirmedBy"`
	PacketConfirmedOn Date   `json:"packetConfirmedOn"`
}

// Centre is the provider applying.
type Centre struct {
	Name string `json:"name"`
	// Address of the premises the programme would be delivered at. A TVET
	// programme is registered for a place as well as a qualification.
	Address string `json:"address"`
	// Office is the TESDA office the application goes to, in the operator's
	// own words. This tool does not hold a list of offices.
	Office string `json:"office"`
	// Registrar is whoever is assembling this packet.
	Registrar string `json:"registrar"`
}

// Programme is what the centre is applying to deliver.
type Programme struct {
	// Qualification as the centre will write it on the application.
	Qualification string `json:"qualification"`
	// ClassSize is the number of trainees per class being applied for. Every
	// per-trainee ratio in the TR is worked against this number, so it is the
	// single figure that moves the equipment answer most.
	ClassSize int `json:"classSize"`
	// SubmitOn is the date the packet is to be lodged — the date a trainer's
	// certificate has to be valid on for the application itself.
	SubmitOn Date `json:"submitOn"`
	// StartsOn and EndsOn are the first and last day of the first run of the
	// programme. A certificate that lapses between them covers part of a
	// programme and not the whole of it.
	StartsOn Date   `json:"startsOn"`
	EndsOn   Date   `json:"endsOn"`
	Note     string `json:"note"`
}

// Trainer is one trainer the centre is putting forward, with the National TVET
// Trainers Certificate (NTTC) details as printed on the certificate itself.
//
// The tool does not judge whether an NTTC satisfies a requirement in the TR —
// that reading belongs to the registrar and to TESDA, not to a program. What it
// does is record which requirement the registrar asserts this trainer answers,
// who asserted it, and whether the certificate's own dates cover the programme.
type Trainer struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	NTTCNumber string `json:"nttcNumber"`
	// NTTCQualification is what the certificate is in, copied from it.
	NTTCQualification string `json:"nttcQualification"`
	NTTCIssuedOn      Date   `json:"nttcIssuedOn"`
	// NTTCValidUntil is the date printed on the certificate. This tool ships
	// no validity period of its own: it does not work this date out, it reads
	// it off the paper.
	NTTCValidUntil Date `json:"nttcValidUntil"`
	// Meets holds the ids of the TR trainer requirements the registrar
	// asserts this trainer answers.
	Meets      []string `json:"meets"`
	AssertedBy string   `json:"assertedBy"`
	AssertedOn Date     `json:"assertedOn"`
	Note       string   `json:"note"`
}

// OnHand is what the centre counted against one line of the TR's tools and
// equipment list.
type OnHand struct {
	// LineID is the TR equipment line this count answers.
	LineID   string `json:"lineId"`
	Quantity Qty    `json:"quantity"`
	// Unit is what was counted, in the counter's words. If it does not match
	// the unit on the TR line, the engine refuses to subtract one from the
	// other and raises that as a gap instead of a number.
	Unit      string `json:"unit"`
	Location  string `json:"location"`
	CountedBy string `json:"countedBy"`
	CountedOn Date   `json:"countedOn"`
	Note      string `json:"note"`
}

// PacketState is how far one document has got.
type PacketState string

const (
	// Missing — not gathered.
	Missing PacketState = "missing"
	// Prepared — the centre has it and has said where it is kept. Nothing is
	// ever uploaded into this tool; a document is a reference, not a copy.
	Prepared PacketState = "prepared"
)

// PacketItem is one document in the submission packet.
type PacketItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Basis is where this line came from: "tool" for the starting list this
	// program ships, "centre" for a line the registrar added. Every "tool"
	// line is shown as unverified until the registrar confirms the list.
	Basis string `json:"basis"`
	// Folder is where this document sits in the working bundle layout, which
	// lives in bundle.go and nowhere else.
	Folder     string      `json:"folder"`
	State      PacketState `json:"state"`
	Reference  string      `json:"reference"`
	PreparedBy string      `json:"preparedBy"`
	PreparedOn Date        `json:"preparedOn"`
	Note       string      `json:"note"`
}

// StarterPacket is the document list this tool starts a centre off with.
//
// IT IS THIS TOOL'S OWN WORKING LIST. It is not a TESDA checklist, it is not
// taken from any circular, and it is not complete. The four lines are the four
// things the catalog entry for this tool names — a TR-aligned competency-based
// curriculum, a shop layout, a tools and equipment list and trainer NTTC proof.
// Every one is marked unverified in the interface until the registrar has
// checked the list against what their own TESDA office is asking for, and until
// then everything this tool prints is stamped DRAFT.
func StarterPacket() []PacketItem {
	lines := []struct{ title, folder string }{
		{"Competency-based curriculum aligned to the Training Regulation", "02-curriculum"},
		{"Shop layout / training facility plan for the premises applied for", "03-facilities"},
		{"List of tools, equipment and materials held, against the TR's list", "04-tools-equipment"},
		{"Trainer qualification proof — NTTC certificate for each trainer", "05-trainers"},
	}
	items := make([]PacketItem, 0, len(lines))
	for _, line := range lines {
		items = append(items, PacketItem{
			ID: slug("", line.title), Title: line.title,
			Basis: "tool", Folder: line.folder, State: Missing,
		})
	}
	return items
}

// New starts an empty register with the starting document list in it.
func New() *Register {
	return &Register{
		Trainers: []Trainer{},
		OnHand:   []OnHand{},
		Packet:   StarterPacket(),
	}
}

// Normalise fills in the slices a hand-edited data file may be missing and
// settles ids, so the rest of the package can stop checking for nil.
func (r *Register) Normalise() {
	if r.Trainers == nil {
		r.Trainers = []Trainer{}
	}
	if r.OnHand == nil {
		r.OnHand = []OnHand{}
	}
	if r.Packet == nil {
		r.Packet = StarterPacket()
	}
	for i := range r.Trainers {
		r.Trainers[i].ID = slug(r.Trainers[i].ID, r.Trainers[i].Name)
		if r.Trainers[i].Meets == nil {
			r.Trainers[i].Meets = []string{}
		}
	}
	for i := range r.Packet {
		r.Packet[i].ID = slug(r.Packet[i].ID, r.Packet[i].Title)
		if r.Packet[i].State != Prepared {
			r.Packet[i].State = Missing
		}
		if strings.TrimSpace(r.Packet[i].Basis) == "" {
			r.Packet[i].Basis = "centre"
		}
		if strings.TrimSpace(r.Packet[i].Folder) == "" {
			r.Packet[i].Folder = DefaultFolder
		}
	}
	if r.TR.Competencies == nil {
		r.TR.Competencies = []Competency{}
	}
	if r.TR.Equipment == nil {
		r.TR.Equipment = []EquipLine{}
	}
	if r.TR.TrainerLines == nil {
		r.TR.TrainerLines = []TrainerLine{}
	}
	if !r.PacketConfirmed {
		r.PacketConfirmedBy, r.PacketConfirmedOn = "", Date{}
	}
}

// ---------- the TR ----------

// LoadTR replaces the loaded Training Regulation data. Loading a different TR
// clears the counts taken against the old one's lines rather than carrying them
// across, because a count against a line that is no longer there is a number
// nobody can trace.
func (r *Register) LoadTR(tr TR) error {
	if err := tr.Validate(); err != nil {
		return err
	}
	same := strings.EqualFold(strings.TrimSpace(tr.Code), strings.TrimSpace(r.TR.Code)) &&
		strings.EqualFold(strings.TrimSpace(tr.Qualification), strings.TrimSpace(r.TR.Qualification))
	// Loading is an operator action, so whatever was confirmed about the old
	// data says nothing about the new. The registrar confirms again.
	tr.Confirmed, tr.ConfirmedBy, tr.ConfirmedOn = false, "", Date{}
	r.TR = tr
	if !same {
		r.OnHand = []OnHand{}
		for i := range r.Trainers {
			r.Trainers[i].Meets = []string{}
		}
	}
	r.Normalise()
	return nil
}

// ConfirmTR records that a named person has read every loaded line back against
// the document. Un-confirming is allowed and clears the name.
func (r *Register) ConfirmTR(confirmed bool, who string, on Date) error {
	if !r.TR.Loaded() {
		return errors.New("there is no TR data loaded to confirm")
	}
	if confirmed && strings.TrimSpace(who) == "" {
		return errors.New("say who read the TR data back against the document")
	}
	r.TR.Confirmed = confirmed
	if confirmed {
		r.TR.ConfirmedBy, r.TR.ConfirmedOn = strings.TrimSpace(who), on
	} else {
		r.TR.ConfirmedBy, r.TR.ConfirmedOn = "", Date{}
	}
	return nil
}

// EquipLineByID finds one line of the loaded TR's equipment list.
func (r *Register) EquipLineByID(id string) (EquipLine, bool) {
	for _, line := range r.TR.Equipment {
		if line.ID == id {
			return line, true
		}
	}
	return EquipLine{}, false
}

// ---------- trainers ----------

// PutTrainer adds or updates a trainer. The id is the name slug, so saving the
// same name twice updates rather than duplicating.
func (r *Register) PutTrainer(t Trainer) (Trainer, error) {
	if strings.TrimSpace(t.Name) == "" {
		return Trainer{}, errors.New("a trainer needs a name")
	}
	if !t.NTTCIssuedOn.Zero() && !t.NTTCValidUntil.Zero() && t.NTTCValidUntil.Before(t.NTTCIssuedOn) {
		return Trainer{}, fmt.Errorf("%s: the certificate cannot run out on %s, before it was issued on %s",
			t.Name, t.NTTCValidUntil, t.NTTCIssuedOn)
	}
	t.ID = slug(t.ID, t.Name)
	if t.Meets == nil {
		t.Meets = []string{}
	}
	kept := t.Meets[:0]
	for _, id := range t.Meets {
		for _, line := range r.TR.TrainerLines {
			if line.ID == id {
				kept = append(kept, id)
				break
			}
		}
	}
	t.Meets = kept
	for i := range r.Trainers {
		if r.Trainers[i].ID == t.ID {
			r.Trainers[i] = t
			return t, nil
		}
	}
	r.Trainers = append(r.Trainers, t)
	return t, nil
}

// RemoveTrainer drops a trainer from the register.
func (r *Register) RemoveTrainer(id string) bool {
	for i := range r.Trainers {
		if r.Trainers[i].ID == id {
			r.Trainers = append(r.Trainers[:i], r.Trainers[i+1:]...)
			return true
		}
	}
	return false
}

// ---------- counts ----------

// PutOnHand records what was counted against one TR equipment line. A count
// against a line the loaded TR does not have is refused: it would sit in the
// file answering nothing.
func (r *Register) PutOnHand(c OnHand) (OnHand, error) {
	line, ok := r.EquipLineByID(strings.TrimSpace(c.LineID))
	if !ok {
		return OnHand{}, fmt.Errorf("the loaded TR has no equipment line %q to count against", c.LineID)
	}
	if c.Quantity < 0 {
		return OnHand{}, fmt.Errorf("%s: a count cannot be negative", line.Item)
	}
	c.LineID = line.ID
	if strings.TrimSpace(c.Unit) == "" {
		c.Unit = line.Unit
	}
	for i := range r.OnHand {
		if r.OnHand[i].LineID == c.LineID {
			r.OnHand[i] = c
			return c, nil
		}
	}
	r.OnHand = append(r.OnHand, c)
	return c, nil
}

// OnHandFor returns the count against one line, and whether one was taken at
// all. Nobody counted and counted nought are different answers, and this tool
// keeps them different all the way to the screen.
func (r *Register) OnHandFor(lineID string) (OnHand, bool) {
	for _, c := range r.OnHand {
		if c.LineID == lineID {
			return c, true
		}
	}
	return OnHand{}, false
}

// OrphanCounts are counts held against lines the loaded TR no longer has. They
// are reported rather than deleted, because a count that vanished silently is
// worse than one that is visibly stranded.
func (r *Register) OrphanCounts() []OnHand {
	out := []OnHand{}
	for _, c := range r.OnHand {
		if _, ok := r.EquipLineByID(c.LineID); !ok {
			out = append(out, c)
		}
	}
	return out
}

// ---------- the document packet ----------

// PutPacketItem adds or updates one document line. A line the registrar adds is
// marked as theirs; the starting lines keep their "tool" basis.
func (r *Register) PutPacketItem(item PacketItem) (PacketItem, error) {
	if strings.TrimSpace(item.Title) == "" {
		return PacketItem{}, errors.New("a document line needs a title")
	}
	if item.State != Prepared {
		item.State = Missing
	}
	if item.State == Prepared && strings.TrimSpace(item.Reference) == "" {
		return PacketItem{}, fmt.Errorf("%s: say where the document is kept before marking it prepared", item.Title)
	}
	if strings.TrimSpace(item.Folder) == "" {
		item.Folder = DefaultFolder
	}
	if !KnownFolder(item.Folder) {
		return PacketItem{}, fmt.Errorf("%q is not a folder of this tool's working bundle layout", item.Folder)
	}
	item.ID = slug(item.ID, item.Title)
	for i := range r.Packet {
		if r.Packet[i].ID == item.ID {
			item.Basis = r.Packet[i].Basis
			r.Packet[i] = item
			return item, nil
		}
	}
	item.Basis = "centre"
	r.Packet = append(r.Packet, item)
	return item, nil
}

// RemovePacketItem drops a document line, including one of the starting ones —
// the starting list is a suggestion and the registrar's own list wins.
func (r *Register) RemovePacketItem(id string) bool {
	for i := range r.Packet {
		if r.Packet[i].ID == id {
			r.Packet = append(r.Packet[:i], r.Packet[i+1:]...)
			return true
		}
	}
	return false
}

// ConfirmPacket records that the registrar has checked the document list
// against what their own TESDA office is asking for.
func (r *Register) ConfirmPacket(confirmed bool, who string, on Date) error {
	if confirmed && strings.TrimSpace(who) == "" {
		return errors.New("say who checked the document list against the office's own list")
	}
	r.PacketConfirmed = confirmed
	if confirmed {
		r.PacketConfirmedBy, r.PacketConfirmedOn = strings.TrimSpace(who), on
	} else {
		r.PacketConfirmedBy, r.PacketConfirmedOn = "", Date{}
	}
	return nil
}
