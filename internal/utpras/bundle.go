package utpras

import (
	"fmt"
	"io"
	"strings"
)

// THE BUNDLE LAYOUT LIVES HERE AND NOWHERE ELSE.
//
// The folder structure below is THIS TOOL'S OWN WORKING LAYOUT. TESDA did not
// prescribe it, no circular was consulted for it, and it is not the structure
// any office requires. It is a sensible way to arrange a pile of paper so that
// the person at the counter can find things, and that is all it is.
//
// It is in one file on purpose: when a centre finds out what their own TESDA
// Provincial or District Office actually wants the bundle to look like, there
// is exactly one place to change it. Nothing else in this program knows the
// shape of a bundle.
//
// Every surface that shows the layout — the interface, the manifest, the README
// and the explainer page — carries BundleLayoutNotice beside it, and the
// manifest is stamped DRAFT until a named person has confirmed the document list
// against the office's own list.

// BundleLayoutNotice is the sentence that goes wherever the layout appears.
const BundleLayoutNotice = "This folder layout is this tool's own working layout, not a TESDA-prescribed structure. Check it, and the document list, against the UTPRAS requirements your own TESDA Provincial or District Office is applying today before you submit anything."

// Folder is one folder of the working layout.
type Folder struct {
	Path    string `json:"path"`
	Purpose string `json:"purpose"`
}

// BundleLayout is the working layout, in order.
func BundleLayout() []Folder {
	return []Folder{
		{"01-application", "The application form and covering letter your TESDA office issues. This tool ships no form: get the current one from the office."},
		{"02-curriculum", "The competency-based curriculum, set out against the TR's units of competency."},
		{"03-facilities", "The shop layout and training facility plan for the premises applied for."},
		{"04-tools-equipment", "The tools, equipment and materials list, and the count behind it."},
		{"05-trainers", "One sub-folder per trainer: the NTTC and whatever the office asks for with it."},
		{"06-other", "Anything else your office asks for that the lines above do not cover."},
	}
}

// DefaultFolder is where a document line goes when nobody has said otherwise.
const DefaultFolder = "06-other"

// KnownFolder reports whether a path is one of the layout's folders.
func KnownFolder(path string) bool {
	for _, f := range BundleLayout() {
		if f.Path == path {
			return true
		}
	}
	return false
}

// WriteManifest writes the bundle manifest: what goes in which folder, what has
// been gathered, what has not, and every gap the engine found, with the
// requirement each one came from.
//
// It is a working sheet to carry to the office, not a submission. The first
// thing on it is whether it is a draft and why.
func WriteManifest(w io.Writer, r *Register, report Report) error {
	out := &manifest{w: w}

	stamp := "DRAFT — NOT FOR SUBMISSION"
	if !report.Draft {
		stamp = "CONFIRMED BY THE CENTRE"
	}
	out.rule()
	out.line("TESDA UTPRAS PROGRAM REGISTRATION — WORKING BUNDLE MANIFEST")
	out.line(stamp)
	out.rule()
	out.blank()

	if report.Draft {
		out.line("Why this manifest is a draft:")
		for _, why := range report.DraftWhy {
			out.line("  - " + why)
		}
		out.blank()
	}

	out.wrap(BundleLayoutNotice)
	out.blank()
	out.wrap("This manifest is produced by a tool that is not connected to TESDA, submits nothing, and makes no finding about whether a programme can be registered. Every line below comes from what this centre typed in.")
	out.blank()

	out.head("THE CENTRE AND THE PROGRAMME")
	out.pair("Centre", r.Centre.Name)
	out.pair("Premises", r.Centre.Address)
	out.pair("TESDA office", r.Centre.Office)
	out.pair("Registrar", r.Centre.Registrar)
	out.pair("Qualification applied for", r.Programme.Qualification)
	out.pair("Trainees per class", classSizeText(r.Programme.ClassSize))
	out.pair("To be lodged on", dateText(r.Programme.SubmitOn))
	out.pair("Programme runs", runText(r.Programme))
	out.pair("Report as of", report.AsOf.String())
	out.blank()

	out.head("THE TRAINING REGULATION DATA THIS WAS CHECKED AGAINST")
	out.wrap(report.TRStamp)
	if r.TR.Loaded() {
		hours, missing := r.TR.TotalHours()
		out.pair("Units of competency loaded", fmt.Sprintf("%d", len(r.TR.Competencies)))
		if missing > 0 {
			out.pair("Nominal hours", fmt.Sprintf("%d, a PARTIAL total — %d loaded units carry no hours", hours, missing))
		} else if len(r.TR.Competencies) > 0 {
			out.pair("Nominal hours", fmt.Sprintf("%d", hours))
		}
		out.pair("Tools and equipment lines loaded", fmt.Sprintf("%d", len(r.TR.Equipment)))
		out.pair("Trainer requirements loaded", fmt.Sprintf("%d", len(r.TR.TrainerLines)))
	}
	out.blank()

	out.head("WHAT WAS CHECKED, AND WHAT WAS NOT")
	for _, c := range report.Coverage {
		state := fmt.Sprintf("%d requirement(s) checked", c.Requirements)
		if !c.Checked {
			state = "NOT CHECKED"
		}
		out.pair(string(c.Area), state)
		if c.Note != "" {
			out.wrapIndent(c.Note, "      ")
		}
	}
	out.blank()

	out.head("THE BUNDLE, FOLDER BY FOLDER")
	placed := map[string]bool{}
	for _, folder := range BundleLayout() {
		out.line(folder.Path + "/")
		out.wrapIndent(folder.Purpose, "    ")
		any := false
		for _, item := range r.Packet {
			if folderOf(item) != folder.Path {
				continue
			}
			any = true
			placed[item.ID] = true
			mark := "[ ]"
			if item.State == Prepared {
				mark = "[x]"
			}
			out.line("    " + mark + " " + item.Title)
			if item.Basis == "tool" {
				out.line("        basis: this tool's own working list — UNVERIFIED")
			} else {
				out.line("        basis: added by this centre")
			}
			if item.State == Prepared {
				out.line("        kept at: " + item.Reference + by(item.PreparedBy, item.PreparedOn))
			} else {
				out.line("        NOT GATHERED")
			}
			if item.Note != "" {
				out.wrapIndent("note: "+item.Note, "        ")
			}
		}
		if folder.Path == "05-trainers" {
			for _, t := range r.Trainers {
				any = true
				out.line("    " + t.ID + "/")
				out.line("        " + t.Name + " — " + certificateLine(t))
				if len(t.Meets) > 0 {
					requirement, _ := r.trainerRequirement(t)
					out.wrapIndent("put forward for: "+requirement+by(t.AssertedBy, t.AssertedOn), "        ")
				} else {
					out.line("        NOT put forward for any requirement in the loaded TR")
				}
			}
		}
		if !any {
			out.line("    (nothing on the list for this folder)")
		}
		out.blank()
	}
	for _, item := range r.Packet {
		if !placed[item.ID] {
			out.line("UNPLACED: " + item.Title + " — folder " + item.Folder + " is not in this layout")
		}
	}

	out.head("TOOLS AND EQUIPMENT, LINE BY LINE")
	if !r.TR.Loaded() || len(r.TR.Equipment) == 0 {
		out.wrap("No tools and equipment list is loaded from the TR. NOTHING was compared. This is not a finding that the centre has everything it needs.")
	}
	for _, line := range r.TR.Equipment {
		_, how, ok := Required(line, r.Programme.ClassSize)
		count, counted := r.OnHandFor(line.ID)
		out.line("  " + line.Item)
		out.wrapIndent("TR requires: "+requirementText(line), "      ")
		if ok {
			out.wrapIndent("For this class: "+how, "      ")
		} else {
			out.wrapIndent("For this class: CANNOT BE WORKED OUT — the trainees per class is not recorded", "      ")
		}
		if counted {
			out.wrapIndent(fmt.Sprintf("Counted: %s %s%s%s", count.Quantity, count.Unit,
				where(count.Location), by(count.CountedBy, count.CountedOn)), "      ")
		} else {
			out.wrapIndent("Counted: NOTHING COUNTED against this line", "      ")
		}
		citation := strings.TrimSpace(line.Citation)
		if citation == "" {
			citation = "no section of the TR was cited when this line was entered"
		}
		out.wrapIndent("From: "+citation, "      ")
	}
	out.blank()

	out.head("GAPS FOUND")
	out.wrap(report.Headline)
	out.blank()
	if len(report.Gaps) == 0 {
		out.wrap("No gap was found against the requirements loaded here. Read the section above before reading that as a clean bill of health: a requirement nobody loaded cannot produce a gap.")
	}
	for i, gap := range report.Gaps {
		out.line(fmt.Sprintf("  %d. [%s · %s] %s", i+1, strings.ToUpper(string(gap.Severity)), gap.Area, gap.What))
		out.wrapIndent(gap.Detail, "      ")
		out.wrapIndent("Requirement: "+gap.Requirement, "      ")
		basis := gap.Basis.Citation
		if gap.Basis.Source != "" {
			basis += " — " + gap.Basis.Source
		}
		if !gap.Basis.Verified {
			basis += " [UNVERIFIED]"
		}
		out.wrapIndent("Basis: "+basis, "      ")
		out.blank()
	}

	out.rule()
	out.wrap(BundleLayoutNotice)
	out.line("Open MSME · TESDA UTPRAS Program Registration Assistant · MIT licensed · runs on your own machine")
	out.rule()
	return out.err
}

// folderOf is where a document line sits in the layout. A line pointing at a
// folder this layout does not have is listed as unplaced rather than quietly
// filed somewhere else.
func folderOf(item PacketItem) string {
	if KnownFolder(item.Folder) {
		return item.Folder
	}
	if strings.TrimSpace(item.Folder) == "" {
		return DefaultFolder
	}
	return ""
}

func classSizeText(n int) string {
	if n <= 0 {
		return "NOT RECORDED"
	}
	return fmt.Sprintf("%d", n)
}

func dateText(d Date) string {
	if d.Zero() {
		return "NOT RECORDED"
	}
	return d.String()
}

func runText(p Programme) string {
	if p.StartsOn.Zero() || p.EndsOn.Zero() {
		return "NOT RECORDED"
	}
	return p.StartsOn.String() + " to " + p.EndsOn.String()
}

// manifest is a tiny writer that keeps the first write error and wraps text at
// a width that prints on A4 and on US Letter.
type manifest struct {
	w   io.Writer
	err error
}

const manifestWidth = 78

func (m *manifest) line(text string) {
	if m.err != nil {
		return
	}
	_, m.err = fmt.Fprintln(m.w, text)
}

func (m *manifest) blank() { m.line("") }
func (m *manifest) rule()  { m.line(strings.Repeat("=", manifestWidth)) }
func (m *manifest) head(t string) {
	m.line(t)
	m.line(strings.Repeat("-", len(t)))
}

func (m *manifest) pair(key, value string) {
	if strings.TrimSpace(value) == "" {
		value = "—"
	}
	m.line(fmt.Sprintf("  %-28s %s", key, value))
}

func (m *manifest) wrap(text string) { m.wrapIndent(text, "  ") }

func (m *manifest) wrapIndent(text, indent string) {
	words := strings.Fields(text)
	if len(words) == 0 {
		return
	}
	row := indent
	for _, word := range words {
		if len(row) > len(indent) && len(row)+1+len(word) > manifestWidth {
			m.line(row)
			row = indent
		}
		if len(row) > len(indent) {
			row += " "
		}
		row += word
	}
	m.line(row)
}
