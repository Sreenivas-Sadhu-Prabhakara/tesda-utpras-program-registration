package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTestServer builds the tool over a data file in the test's own directory,
// with the repository's real web and trdata folders behind it.
func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "record.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	return NewServer(store, os.DirFS("web"), os.DirFS(".")), path
}

func do(t *testing.T, s *Server, method, target, body string) (int, string) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func mustDo(t *testing.T, s *Server, method, target, body string) string {
	t.Helper()
	code, text := do(t, s, method, target, body)
	if code != http.StatusOK {
		t.Fatalf("%s %s = %d: %s", method, target, code, text)
	}
	return text
}

// A TR a test loads. It holds no Training Regulation content; the citations say
// so. The engine is what these tests exercise.
const testTRBody = `{
  "qualification": "Test Qualification NC II",
  "code": "TEST-NC-II",
  "source": {"document": "a fixture for this tool's tests — NOT a Training Regulation",
             "reference": "server_test.go", "promulgated": "n/a", "enteredBy": "a test", "enteredOn": "2026-06-01"},
  "competencies": [{"code": "TQ-01", "title": "A unit", "group": "core", "hours": 40, "citation": "fixture"}],
  "equipment": [{"id": "oven", "item": "Oven", "category": "equipment", "quantity": "1", "unit": "unit",
                 "per": "trainees", "perTrainees": 5, "citation": "fixture line 1", "note": ""}],
  "trainerLines": [{"id": "trainer-1", "text": "A trainer qualification the TR requires", "citation": "fixture"}],
  "notes": "a test fixture",
  "confirmed": false, "confirmedBy": "", "confirmedOn": ""
}`

func TestFreshStateSaysNothingIsLoaded(t *testing.T) {
	s, path := newTestServer(t)

	var state struct {
		TRStamp string `json:"trStamp"`
		Packet  []struct {
			Basis string `json:"basis"`
			State string `json:"state"`
		} `json:"packet"`
		Layout []struct {
			Path string `json:"path"`
		} `json:"layout"`
		Notice   string `json:"layoutNotice"`
		DataFile string `json:"dataFile"`
	}
	if err := json.Unmarshal([]byte(mustDo(t, s, "GET", "/api/state", "")), &state); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(state.TRStamp, "no Training Regulation data loaded") {
		t.Errorf("stamp = %q", state.TRStamp)
	}
	if len(state.Packet) != 4 {
		t.Errorf("the starting document list has %d lines, want 4", len(state.Packet))
	}
	for _, item := range state.Packet {
		if item.Basis != "tool" {
			t.Errorf("a starting line claims basis %q, not this tool's own", item.Basis)
		}
	}
	if len(state.Layout) == 0 || state.Notice == "" {
		t.Error("the state does not carry the bundle layout and its notice")
	}
	if state.DataFile == "" {
		t.Error("the state does not say which file it is editing")
	}

	// Reading the tool leaves nothing behind.
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the data file was created by a read: %v", err)
	}
}

func TestReportWithNoTRSaysNothingWasChecked(t *testing.T) {
	s, _ := newTestServer(t)
	body := mustDo(t, s, "GET", "/api/report", "")
	if !strings.Contains(body, "Nothing has been checked") {
		t.Errorf("report = %s", body)
	}
	if !strings.Contains(body, `"draft":true`) {
		t.Error("a report with no TR is not stamped a draft")
	}
}

func TestBlankTemplateIsRefusedWithAUsefulReason(t *testing.T) {
	s, _ := newTestServer(t)
	raw, err := os.ReadFile("trdata/TEMPLATE-training-regulation.json")
	if err != nil {
		t.Fatal(err)
	}
	code, body := do(t, s, "POST", "/api/tr", string(raw))
	if code != http.StatusBadRequest {
		t.Fatalf("the blank template loaded: %d %s", code, body)
	}
	if !strings.Contains(body, "qualification title") {
		t.Errorf("the refusal does not say what is missing: %s", body)
	}

	// The template the interface hands out is the same file.
	served := mustDo(t, s, "GET", "/api/tr-template.json", "")
	if served != string(raw) {
		t.Error("the served template is not the repository's own")
	}
}

func TestWholeRunThroughTheAPI(t *testing.T) {
	s, path := newTestServer(t)

	mustDo(t, s, "PUT", "/api/centre", `{"name":"A Centre","address":"Somewhere","office":"a TESDA office","registrar":"The Registrar"}`)
	mustDo(t, s, "PUT", "/api/programme", `{"qualification":"Test Qualification NC II","classSize":20,
		"submitOn":"2026-06-01","startsOn":"2026-07-01","endsOn":"2026-12-15","note":""}`)
	mustDo(t, s, "POST", "/api/tr", testTRBody)

	// Three ovens against "1 per 5 trainees" for a class of twenty: short one.
	mustDo(t, s, "PUT", "/api/onhand", `{"lineId":"oven","quantity":"3","unit":"unit",
		"location":"the bakery shop","countedBy":"The Registrar","countedOn":"2026-05-20","note":""}`)

	report := mustDo(t, s, "GET", "/api/report?asOf=2026-06-01", "")
	if !strings.Contains(report, "short 1 unit of 4") {
		t.Errorf("the ratio shortfall is not in the report: %s", report)
	}
	if !strings.Contains(report, "fixture line 1") {
		t.Error("the gap does not cite the TR line it came from")
	}

	// A trainer whose certificate covers the application but not the programme.
	mustDo(t, s, "PUT", "/api/trainer", `{"id":"","name":"Midway Trainer","nttcNumber":"NTTC-3",
		"nttcQualification":"Test Qualification NC II","nttcIssuedOn":"2021-09-01","nttcValidUntil":"2026-09-30",
		"meets":["trainer-1"],"assertedBy":"The Registrar","assertedOn":"2026-05-20","note":""}`)
	report = mustDo(t, s, "GET", "/api/report?asOf=2026-06-01", "")
	if !strings.Contains(report, "not the whole programme") {
		t.Errorf("the mid-programme lapse is not in the report: %s", report)
	}

	// The manifest comes out as a draft and owns its layout.
	manifest := mustDo(t, s, "GET", "/api/bundle.txt?asOf=2026-06-01", "")
	for _, want := range []string{"DRAFT — NOT FOR SUBMISSION", "04-tools-equipment", "Midway Trainer", "working layout"} {
		if !strings.Contains(strings.Join(strings.Fields(manifest), " "), want) {
			t.Errorf("the manifest does not carry %q", want)
		}
	}

	// Gather the documents, confirm both lists, and the draft stamp clears.
	var state struct {
		Packet []struct {
			ID     string `json:"id"`
			Title  string `json:"title"`
			Folder string `json:"folder"`
		} `json:"packet"`
	}
	if err := json.Unmarshal([]byte(mustDo(t, s, "GET", "/api/state", "")), &state); err != nil {
		t.Fatal(err)
	}
	for _, item := range state.Packet {
		payload, err := json.Marshal(map[string]any{
			"id": item.ID, "title": item.Title, "folder": item.Folder, "state": "prepared",
			"reference": "binders/utpras/" + item.ID + ".pdf", "preparedBy": "The Registrar",
			"preparedOn": "2026-05-25", "note": "", "basis": "tool",
		})
		if err != nil {
			t.Fatal(err)
		}
		mustDo(t, s, "PUT", "/api/packet", string(payload))
	}
	mustDo(t, s, "PUT", "/api/tr/confirm", `{"confirmed":true,"by":"The Registrar","on":"2026-06-01"}`)
	mustDo(t, s, "PUT", "/api/packet/confirm", `{"confirmed":true,"by":"The Registrar","on":"2026-06-01"}`)

	report = mustDo(t, s, "GET", "/api/report?asOf=2026-06-01", "")
	if !strings.Contains(report, `"draft":false`) {
		t.Errorf("still a draft after both confirmations: %s", report)
	}
	if !strings.Contains(report, "short 1 unit of 4") {
		t.Error("confirming the lists made a real shortfall disappear")
	}

	// Everything survives a restart, and the file is the centre's alone.
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("the data file was never written: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("the data file is %o; it holds trainer certificate numbers and should be 600", mode)
	}
	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	restarted := NewServer(reopened, os.DirFS("web"), os.DirFS("."))
	report = mustDo(t, restarted, "GET", "/api/report?asOf=2026-06-01", "")
	if !strings.Contains(report, "short 1 unit of 4") || !strings.Contains(report, `"draft":false`) {
		t.Errorf("the record did not survive a restart: %s", report)
	}
}

func TestBadInputIsRefused(t *testing.T) {
	s, _ := newTestServer(t)
	mustDo(t, s, "POST", "/api/tr", testTRBody)

	cases := []struct {
		name, method, target, body string
		want                       int
	}{
		{"an unknown field", "PUT", "/api/programme", `{"classSize":10,"surprise":true}`, http.StatusBadRequest},
		{"a class size that is not one", "PUT", "/api/programme", `{"classSize":-4}`, http.StatusBadRequest},
		{"an impossible date", "PUT", "/api/trainer", `{"name":"T","nttcValidUntil":"2027-02-29"}`, http.StatusBadRequest},
		{"a certificate that lapses before it is issued", "PUT", "/api/trainer",
			`{"name":"T","nttcIssuedOn":"2026-01-01","nttcValidUntil":"2025-01-01"}`, http.StatusBadRequest},
		{"a count against a line the TR has not got", "PUT", "/api/onhand",
			`{"lineId":"nothing-like-it","quantity":"1","unit":"unit"}`, http.StatusBadRequest},
		{"a quantity of \"plenty\"", "PUT", "/api/onhand", `{"lineId":"oven","quantity":"plenty","unit":"unit"}`, http.StatusBadRequest},
		{"a document in a folder this layout has not got", "PUT", "/api/packet",
			`{"title":"Something","folder":"99-nowhere"}`, http.StatusBadRequest},
		{"a document prepared with no note of where it is", "PUT", "/api/packet",
			`{"title":"Something","folder":"06-other","state":"prepared"}`, http.StatusBadRequest},
		{"confirming with nobody's name on it", "PUT", "/api/tr/confirm", `{"confirmed":true,"by":"  "}`, http.StatusBadRequest},
		{"an as-of date that is not a date", "GET", "/api/report?asOf=last+Tuesday", "", http.StatusBadRequest},
		{"a trainer who is not on the register", "DELETE", "/api/trainer?id=nobody", "", http.StatusNotFound},
		{"a document that is not on the list", "DELETE", "/api/packet?id=nothing", "", http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, body := do(t, s, tc.method, tc.target, tc.body)
			if code != tc.want {
				t.Fatalf("got %d, want %d: %s", code, tc.want, body)
			}
			if !strings.Contains(body, `"error"`) {
				t.Errorf("the refusal carries no reason: %s", body)
			}
		})
	}
}

func TestADataFileThatWillNotParseStopsTheTool(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("{ this is not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(path); err == nil {
		t.Fatal("a corrupt data file was read as an empty record, which looks like a centre that recorded nothing")
	}
}

func TestTheInterfaceIsServed(t *testing.T) {
	s, _ := newTestServer(t)
	code, body := do(t, s, "GET", "/", "")
	if code != http.StatusOK || !strings.Contains(body, "UTPRAS") {
		t.Fatalf("the interface is not served: %d", code)
	}
}
