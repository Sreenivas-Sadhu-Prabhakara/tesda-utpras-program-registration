package utpras

import (
	"errors"
	"fmt"
	"strings"
)

// This file holds the shape of a Training Regulation as this tool stores it.
// It holds NO Training Regulation content, and it never will.
//
// A Training Regulation is a document TESDA promulgates for a qualification.
// Its units of competency, its list of tools, equipment and materials, and the
// trainer's qualifications it requires are published, specific and different
// for every qualification. This tool ships none of them, because a plausible
// wrong tools list with TESDA's name near it is far more dangerous to a centre
// than an empty one it has to fill in from the document on its own desk.
//
// So the TR is the operator's to load, from their own copy, and every line they
// load carries their own citation of where in that document it is printed. The
// engine then reports gaps against what was loaded and names the line each gap
// came from. Nothing in this tool asserts what any TR requires.

// Per says whether a quantity in the TR's list is written against the class as
// a whole or against a number of trainees.
type Per string

const (
	// PerClass — "4 units" for the class, however many trainees there are.
	PerClass Per = "class"
	// PerTrainees — "1 unit per 5 trainees", the ratio form. This is the one
	// that catches centres out: the printed number is small and looks met.
	PerTrainees Per = "trainees"
)

// Source stamps where the loaded TR data came from. It is required: a
// requirements list with no stated source is a list nobody can check, and this
// tool will not load one.
type Source struct {
	// Document is what the operator's copy is called, in their words — e.g.
	// "TESDA Training Regulations, Bread and Pastry Production NC II".
	Document string `json:"document"`
	// Reference is where that copy came from: a TESDA office, a printed
	// circular, a file on this machine, a page on tesda.gov.ph.
	Reference string `json:"reference"`
	// Promulgated is the date printed on the document, in the operator's own
	// words, because TRs state it in several formats and this tool does not
	// reformat a date it did not parse.
	Promulgated string `json:"promulgated"`
	// EnteredBy and EnteredOn record who typed this in and when.
	EnteredBy string `json:"enteredBy"`
	EnteredOn Date   `json:"enteredOn"`
}

// Stated reports whether the source is filled in well enough to load.
func (s Source) Stated() bool {
	return strings.TrimSpace(s.Document) != "" && strings.TrimSpace(s.Reference) != ""
}

// Competency is one unit of competency as printed in the TR.
type Competency struct {
	Code  string `json:"code"`
	Title string `json:"title"`
	// Group is the TR's own grouping of the unit, in the operator's words.
	Group string `json:"group"`
	// Hours is the nominal training hours printed against the unit; 0 means
	// none was recorded, which is reported as such and never as zero hours.
	Hours    int    `json:"hours"`
	Citation string `json:"citation"`
}

// EquipLine is one line of the TR's tools, equipment and materials list.
type EquipLine struct {
	ID   string `json:"id"`
	Item string `json:"item"`
	// Category is the operator's own grouping — tool, equipment, material,
	// facility. The tool only groups the report by it.
	Category string `json:"category"`
	Quantity Qty    `json:"quantity"`
	// Unit is the operator's own word for what is counted: unit, pc, set, kg.
	// Nothing is converted between units anywhere in this tool.
	Unit        string `json:"unit"`
	Per         Per    `json:"per"`
	PerTrainees int    `json:"perTrainees"`
	// Citation is where in the TR this line is printed, in the operator's
	// words. Every gap raised from this line shows it.
	Citation string `json:"citation"`
	Note     string `json:"note"`
}

// TrainerLine is one trainer qualification the TR requires, as printed.
type TrainerLine struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Citation string `json:"citation"`
}

// TR is the Training Regulation data a centre has loaded for the qualification
// it is registering.
type TR struct {
	Qualification string        `json:"qualification"`
	Code          string        `json:"code"`
	Source        Source        `json:"source"`
	Competencies  []Competency  `json:"competencies"`
	Equipment     []EquipLine   `json:"equipment"`
	TrainerLines  []TrainerLine `json:"trainerLines"`
	// Notes is the operator's own note about this data — which pages it was
	// typed from, what is still missing, who to ask.
	Notes string `json:"notes"`
	// Confirmed is set by the operator, in the interface, to say they have
	// read every loaded line back against the document itself. Until it is
	// set, every output of this tool is stamped DRAFT.
	Confirmed   bool   `json:"confirmed"`
	ConfirmedBy string `json:"confirmedBy"`
	ConfirmedOn Date   `json:"confirmedOn"`
}

// Loaded reports whether there is a TR here at all. An unloaded TR is not an
// empty one: it means nothing has been checked, and the report says so instead
// of reporting no gaps.
func (t *TR) Loaded() bool {
	return t != nil && strings.TrimSpace(t.Qualification) != "" && t.Source.Stated()
}

// Validate refuses a TR that cannot be reported against honestly.
func (t *TR) Validate() error {
	if strings.TrimSpace(t.Qualification) == "" {
		return errors.New("the TR needs the qualification title printed on it")
	}
	if !t.Source.Stated() {
		return errors.New("the TR needs its source: what the document is called, and where your copy came from")
	}
	seen := map[string]bool{}
	for i := range t.Equipment {
		line := &t.Equipment[i]
		if strings.TrimSpace(line.Item) == "" {
			return fmt.Errorf("equipment line %d has no item name", i+1)
		}
		if line.Quantity <= 0 {
			return fmt.Errorf("%q: the TR's quantity must be more than nought", line.Item)
		}
		switch line.Per {
		case PerClass:
			line.PerTrainees = 0
		case PerTrainees:
			if line.PerTrainees < 1 {
				return fmt.Errorf("%q is written per so many trainees, so it needs that number", line.Item)
			}
		default:
			return fmt.Errorf("%q: %q is not how a quantity is written — use %q or %q",
				line.Item, line.Per, PerClass, PerTrainees)
		}
		if strings.TrimSpace(line.Unit) == "" {
			line.Unit = "unit"
		}
		line.ID = slug(line.ID, line.Item)
		if seen[line.ID] {
			return fmt.Errorf("%q appears twice in the equipment list; give one of them its own id", line.Item)
		}
		seen[line.ID] = true
	}
	trainerIDs := map[string]bool{}
	for i := range t.TrainerLines {
		line := &t.TrainerLines[i]
		if strings.TrimSpace(line.Text) == "" {
			return fmt.Errorf("trainer requirement %d has no text", i+1)
		}
		line.ID = slug(line.ID, line.Text)
		if trainerIDs[line.ID] {
			line.ID = fmt.Sprintf("%s-%d", line.ID, i+1)
		}
		trainerIDs[line.ID] = true
	}
	if !t.Confirmed {
		t.ConfirmedBy, t.ConfirmedOn = "", Date{}
	}
	return nil
}

// Stamp is the short description of the loaded TR that goes on every gap, every
// screen and the first line of the bundle manifest.
func (t *TR) Stamp() string {
	if !t.Loaded() {
		return "no Training Regulation data loaded"
	}
	parts := []string{t.Qualification}
	if code := strings.TrimSpace(t.Code); code != "" {
		parts = append(parts, "("+code+")")
	}
	parts = append(parts, "— "+t.Source.Document)
	if p := strings.TrimSpace(t.Source.Promulgated); p != "" {
		parts = append(parts, "promulgated "+p)
	}
	parts = append(parts, "entered from: "+t.Source.Reference)
	if t.Confirmed {
		parts = append(parts, "read back against the document"+by(t.ConfirmedBy, t.ConfirmedOn))
	} else {
		parts = append(parts, "NOT yet read back against the document")
	}
	return strings.Join(parts, " ")
}

func by(who string, on Date) string {
	who = strings.TrimSpace(who)
	switch {
	case who != "" && !on.Zero():
		return " by " + who + " on " + on.String()
	case who != "":
		return " by " + who
	case !on.Zero():
		return " on " + on.String()
	}
	return ""
}

// TotalHours adds the nominal hours of every loaded unit of competency, and
// says how many units carried none, because a total that silently treats a
// missing figure as nought is a wrong total.
func (t *TR) TotalHours() (hours int, missing int) {
	for _, c := range t.Competencies {
		if c.Hours <= 0 {
			missing++
			continue
		}
		hours += c.Hours
	}
	return hours, missing
}

// slug turns a name into a stable id, keeping an id the operator gave.
func slug(given, from string) string {
	if s := strings.TrimSpace(given); s != "" {
		return s
	}
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(from)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "item"
	}
	if len(out) > 60 {
		out = strings.Trim(out[:60], "-")
	}
	return out
}
