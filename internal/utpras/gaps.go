package utpras

import (
	"fmt"
	"sort"
	"strings"
)

// The gap engine.
//
// It compares what a centre has recorded against the Training Regulation lines
// the centre loaded, and reports every place the record does not show the
// requirement met. Three rules hold throughout:
//
//  1. Every gap names the requirement it came from and where that requirement
//     was read from. There is no bare "not compliant" anywhere in this file.
//  2. Nothing loaded means nothing checked. An area with no requirements in it
//     reports "no TR data", never "no gaps" — an empty result that reads as all
//     clear is the one failure this tool must not have.
//  3. Not recorded is not the same as met. An uncounted item, a certificate
//     with no expiry typed in and a document nobody gathered are all gaps.
//
// The engine makes no finding about TESDA's rules and no finding about whether
// a programme can be registered. It reports the centre's own record against the
// centre's own loaded TR.

// Area is the part of the application a gap belongs to.
type Area string

const (
	AreaTR        Area = "tr"
	AreaProgramme Area = "programme"
	AreaEquipment Area = "equipment"
	AreaTrainers  Area = "trainers"
	AreaPacket    Area = "packet"
)

// Severity is how a gap should be read.
type Severity string

const (
	// Blocking — the record does not show this requirement met. Short of the
	// quantity, nothing counted, a lapsed certificate, a document nobody has.
	Blocking Severity = "blocking"
	// Check — this tool cannot settle it and a person has to. A unit it will
	// not convert, a figure that was never entered, a requirement whose basis
	// is unverified.
	Check Severity = "check"
	// NoData — nothing was loaded here, so nothing was checked.
	NoData Severity = "nodata"
)

// Basis is where a requirement came from. It travels with every gap so the
// screen can never show a verdict without showing what it rests on.
type Basis struct {
	// Kind: "tr" for a line of the loaded Training Regulation, "tool" for a
	// line of this program's own working list, "record" for something the
	// centre itself recorded.
	Kind string `json:"kind"`
	// Citation is where the requirement is printed, in the operator's words.
	Citation string `json:"citation"`
	// Source is the stamp of the document the TR data was entered from.
	Source string `json:"source"`
	// Verified is true only where a person has read the requirement back
	// against the document it is printed in.
	Verified bool `json:"verified"`
}

// Gap is one place the record does not show a loaded requirement met.
type Gap struct {
	Area     Area     `json:"area"`
	Severity Severity `json:"severity"`
	// Ref points at the row this is about, so the interface can link to it.
	Ref string `json:"ref"`
	// What is the gap in one line.
	What string `json:"what"`
	// Detail is the arithmetic or the dates, spelled out.
	Detail string `json:"detail"`
	// Requirement is the requirement text exactly as it was loaded.
	Requirement string `json:"requirement"`
	Basis       Basis  `json:"basis"`
}

// Coverage says, for one area, whether anything was actually checked. It is
// what stops a short gap list being read as a clean bill of health.
type Coverage struct {
	Area Area `json:"area"`
	// Requirements is how many requirements were found to check against.
	Requirements int `json:"requirements"`
	// Checked is false when there was nothing to check against.
	Checked bool   `json:"checked"`
	Note    string `json:"note"`
}

// Counts totals the gaps by severity.
type Counts struct {
	Blocking int `json:"blocking"`
	Check    int `json:"check"`
	NoData   int `json:"noData"`
}

// Report is the whole answer.
type Report struct {
	AsOf     Date       `json:"asOf"`
	TRLoaded bool       `json:"trLoaded"`
	TRStamp  string     `json:"trStamp"`
	Headline string     `json:"headline"`
	Draft    bool       `json:"draft"`
	DraftWhy []string   `json:"draftWhy"`
	Counts   Counts     `json:"counts"`
	Coverage []Coverage `json:"coverage"`
	Gaps     []Gap      `json:"gaps"`
}

// Required works out how much of one TR line a class of the given size needs.
//
// A quantity written per so many trainees divides and rounds UP: nineteen
// trainees at one workstation per five need four workstations. Rounding down
// would understate the requirement, which is the error this tool exists to
// catch, so the direction is fixed and tested.
//
// The second return is the arithmetic in words, shown beside every gap. The
// third is false when the sum cannot be done at all — a ratio with no class
// size behind it — which is reported as something to settle, never as nought.
func Required(line EquipLine, trainees int) (Qty, string, bool) {
	switch line.Per {
	case PerClass:
		return line.Quantity, fmt.Sprintf("the TR asks for %s %s for the class, whatever its size",
			line.Quantity, line.Unit), true
	case PerTrainees:
		if trainees <= 0 {
			return 0, "", false
		}
		groups := Groups(trainees, line.PerTrainees)
		required := line.Quantity * Qty(groups)
		return required, fmt.Sprintf(
			"the TR asks for %s %s per %d trainees; %d trainees make %d such groups (%d ÷ %d rounded up), so %s %s",
			line.Quantity, line.Unit, line.PerTrainees, trainees, groups, trainees, line.PerTrainees,
			required, line.Unit), true
	}
	return 0, "", false
}

// basisOf builds the basis for a gap raised from a TR line.
func (r *Register) basisOf(citation string) Basis {
	text := strings.TrimSpace(citation)
	if text == "" {
		text = "no section of the TR was cited against this line when it was entered"
	}
	return Basis{Kind: "tr", Citation: text, Source: r.TR.Stamp(), Verified: r.TR.Confirmed}
}

// EquipmentGaps reports the tools and equipment list against what was counted.
func (r *Register) EquipmentGaps() ([]Gap, Coverage) {
	gaps := []Gap{}
	coverage := Coverage{Area: AreaEquipment, Requirements: len(r.TR.Equipment)}

	if !r.TR.Loaded() {
		coverage.Note = "no Training Regulation data is loaded, so no equipment has been checked"
		return gaps, coverage
	}
	if len(r.TR.Equipment) == 0 {
		coverage.Note = "the loaded TR data carries no tools, equipment or materials list, so NOTHING has been checked here — this is not a finding that the centre has everything"
		gaps = append(gaps, Gap{
			Area: AreaEquipment, Severity: NoData, Ref: "equipment",
			What:        "No tools and equipment list is loaded from the TR",
			Detail:      "Nothing was compared. Enter the TR's own tools, equipment and materials list, line by line, from your copy of the document.",
			Requirement: "the TR's list of tools, equipment and materials",
			Basis:       Basis{Kind: "tr", Citation: "not loaded", Source: r.TR.Stamp()},
		})
		return gaps, coverage
	}
	coverage.Checked = true

	for _, line := range r.TR.Equipment {
		basis := r.basisOf(line.Citation)
		required, how, ok := Required(line, r.Programme.ClassSize)
		if !ok {
			gaps = append(gaps, Gap{
				Area: AreaEquipment, Severity: Check, Ref: line.ID,
				What: line.Item + ": the class size is needed before this ratio can be worked out",
				Detail: fmt.Sprintf("The TR writes this as %s %s per %d trainees. Record the number of trainees per class the programme is applying for and the requirement follows from it.",
					line.Quantity, line.Unit, line.PerTrainees),
				Requirement: line.Item, Basis: basis,
			})
			continue
		}

		count, counted := r.OnHandFor(line.ID)
		if !counted {
			gaps = append(gaps, Gap{
				Area: AreaEquipment, Severity: Blocking, Ref: line.ID,
				What:        line.Item + ": nothing counted against this requirement",
				Detail:      how + ". No count has been recorded, so this tool cannot say the requirement is met — and does not say it is.",
				Requirement: requirementText(line), Basis: basis,
			})
			continue
		}

		if !sameUnit(count.Unit, line.Unit) {
			gaps = append(gaps, Gap{
				Area: AreaEquipment, Severity: Check, Ref: line.ID,
				What: line.Item + ": counted in a different unit from the TR's",
				Detail: fmt.Sprintf("The TR line is in %q and the count is %s %q. This tool does not convert between units — nothing was subtracted. Count again in the TR's own unit, or correct the TR line.",
					line.Unit, count.Quantity, count.Unit),
				Requirement: requirementText(line), Basis: basis,
			})
			continue
		}

		if count.Quantity < required {
			short := required - count.Quantity
			gaps = append(gaps, Gap{
				Area: AreaEquipment, Severity: Blocking, Ref: line.ID,
				What: fmt.Sprintf("%s: short %s %s of %s", line.Item, short, line.Unit, required),
				Detail: fmt.Sprintf("%s. %s %s counted%s.", how, count.Quantity, line.Unit,
					where(count.Location)),
				Requirement: requirementText(line), Basis: basis,
			})
		}
	}

	for _, orphan := range r.OrphanCounts() {
		gaps = append(gaps, Gap{
			Area: AreaEquipment, Severity: Check, Ref: orphan.LineID,
			What: "A count is held against a requirement the loaded TR no longer has: " + orphan.LineID,
			Detail: fmt.Sprintf("%s %s was counted against line %q, which is not in the TR data now loaded. It answers nothing. Delete it, or load the TR it belongs to.",
				orphan.Quantity, orphan.Unit, orphan.LineID),
			Requirement: "none — the line is gone",
			Basis:       Basis{Kind: "record", Citation: "a count in this centre's own record"},
		})
	}
	return gaps, coverage
}

func requirementText(line EquipLine) string {
	if line.Per == PerTrainees {
		return fmt.Sprintf("%s — %s %s per %d trainees", line.Item, line.Quantity, line.Unit, line.PerTrainees)
	}
	return fmt.Sprintf("%s — %s %s per class", line.Item, line.Quantity, line.Unit)
}

func sameUnit(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func where(location string) string {
	if s := strings.TrimSpace(location); s != "" {
		return " at " + s
	}
	return ""
}

// TrainerGaps reports the TR's trainer qualification requirements against the
// trainers on the register, and every recorded NTTC against the programme's own
// dates.
//
// Whether an NTTC answers a requirement printed in a TR is a reading for the
// registrar and for TESDA. This tool does not make it: it records which
// requirement the registrar put each trainer forward for, shows that assertion
// with the name against it, and checks the one thing that is arithmetic — that
// the certificate's dates cover the application and the programme.
func (r *Register) TrainerGaps(asOf Date) ([]Gap, Coverage) {
	gaps := []Gap{}
	coverage := Coverage{Area: AreaTrainers, Requirements: len(r.TR.TrainerLines)}

	switch {
	case !r.TR.Loaded():
		coverage.Note = "no Training Regulation data is loaded, so no trainer requirement has been checked"
	case len(r.TR.TrainerLines) == 0:
		coverage.Note = "the loaded TR data carries no trainer qualification requirements, so NO REQUIREMENT has been checked — only the certificate dates below"
		gaps = append(gaps, Gap{
			Area: AreaTrainers, Severity: NoData, Ref: "trainer-requirements",
			What:        "No trainer qualification requirements are loaded from the TR",
			Detail:      "Nothing was compared. Enter the trainer's qualifications the TR prints for this qualification, in its own words, from your copy of the document.",
			Requirement: "the TR's trainer qualification requirements",
			Basis:       Basis{Kind: "tr", Citation: "not loaded", Source: r.TR.Stamp()},
		})
	default:
		coverage.Checked = true
	}

	// Each loaded requirement needs somebody put forward for it.
	for _, line := range r.TR.TrainerLines {
		var named []string
		for _, t := range r.Trainers {
			for _, id := range t.Meets {
				if id == line.ID {
					named = append(named, t.Name)
				}
			}
		}
		if len(named) == 0 {
			gaps = append(gaps, Gap{
				Area: AreaTrainers, Severity: Blocking, Ref: line.ID,
				What:        "No trainer is put forward for a requirement in the loaded TR",
				Detail:      "Add the trainer who answers this requirement and record which requirement they answer. This tool does not decide whether a certificate answers it; the registrar does, and their name goes on the record.",
				Requirement: line.Text, Basis: r.basisOf(line.Citation),
			})
		}
	}

	// The programme's own dates are what a certificate is checked against.
	packetDay := r.Programme.SubmitOn
	if packetDay.Zero() {
		packetDay = asOf
	}

	for _, t := range r.Trainers {
		req, basis := r.trainerRequirement(t)

		if strings.TrimSpace(t.NTTCNumber) == "" {
			gaps = append(gaps, Gap{
				Area: AreaTrainers, Severity: Blocking, Ref: t.ID,
				What:        t.Name + ": no NTTC number recorded",
				Detail:      "Copy the certificate number from the certificate itself. A trainer with no certificate number on the record is not evidenced, whatever they hold.",
				Requirement: req, Basis: basis,
			})
		}

		if t.NTTCValidUntil.Zero() {
			gaps = append(gaps, Gap{
				Area: AreaTrainers, Severity: Blocking, Ref: t.ID,
				What:        t.Name + ": no NTTC expiry date recorded",
				Detail:      "This tool holds no validity period of its own and will not work this date out — copy it from the certificate. Until it is recorded the certificate cannot be called valid on any date, and this tool does not call it valid.",
				Requirement: req, Basis: basis,
			})
		} else if t.NTTCValidUntil.Before(packetDay) {
			gaps = append(gaps, Gap{
				Area: AreaTrainers, Severity: Blocking, Ref: t.ID,
				What: fmt.Sprintf("%s: NTTC ran out on %s, %d days before the packet date of %s",
					t.Name, t.NTTCValidUntil, DaysBetween(t.NTTCValidUntil, packetDay), packetDay),
				Detail:      certificateLine(t) + ". It does not cover the day the application is to be lodged.",
				Requirement: req, Basis: basis,
			})
		} else if !r.Programme.EndsOn.Zero() && t.NTTCValidUntil.Before(r.Programme.EndsOn) {
			// Valid when the packet goes in, and gone before the programme
			// finishes. This is the case a date-on-the-day check misses.
			gaps = append(gaps, Gap{
				Area: AreaTrainers, Severity: Blocking, Ref: t.ID,
				What: fmt.Sprintf("%s: NTTC runs to %s and the programme runs to %s — it covers the application but not the whole programme",
					t.Name, t.NTTCValidUntil, r.Programme.EndsOn),
				Detail: fmt.Sprintf("%s. Valid on the packet date of %s, then %d of the programme's days from %s to %s are left uncovered.",
					certificateLine(t), packetDay,
					DaysBetween(t.NTTCValidUntil, r.Programme.EndsOn),
					r.Programme.StartsOn, r.Programme.EndsOn),
				Requirement: req, Basis: basis,
			})
		}

		if len(t.Meets) == 0 && len(r.TR.TrainerLines) > 0 {
			gaps = append(gaps, Gap{
				Area: AreaTrainers, Severity: Check, Ref: t.ID,
				What:        t.Name + ": not put forward for any requirement in the loaded TR",
				Detail:      "Record which of the TR's trainer requirements this trainer answers, or take them off this programme's register.",
				Requirement: "one of the TR's trainer qualification requirements",
				Basis:       Basis{Kind: "record", Citation: "this centre's own record", Source: r.TR.Stamp(), Verified: r.TR.Confirmed},
			})
		}
	}

	if len(r.Trainers) == 0 {
		gaps = append(gaps, Gap{
			Area: AreaTrainers, Severity: Blocking, Ref: "trainers",
			What:        "No trainers are on this programme's register",
			Detail:      "No certificate dates have been checked, because there are none here to check.",
			Requirement: "the TR's trainer qualification requirements",
			Basis:       Basis{Kind: "tr", Citation: trainerCitation(r), Source: r.TR.Stamp(), Verified: r.TR.Confirmed},
		})
	}
	return gaps, coverage
}

func trainerCitation(r *Register) string {
	if len(r.TR.TrainerLines) == 0 {
		return "not loaded"
	}
	return r.TR.TrainerLines[0].Citation
}

// trainerRequirement is the requirement text a trainer was put forward for, and
// its basis. Where the registrar has not said, the gap rests on the programme's
// own recorded dates rather than on any requirement, and says so.
func (r *Register) trainerRequirement(t Trainer) (string, Basis) {
	var texts []string
	var citation string
	for _, id := range t.Meets {
		for _, line := range r.TR.TrainerLines {
			if line.ID == id {
				texts = append(texts, line.Text)
				if citation == "" {
					citation = line.Citation
				}
			}
		}
	}
	if len(texts) == 0 {
		return "the programme dates recorded in this tool — no TR trainer requirement has been matched to this trainer",
			Basis{Kind: "record", Citation: "this centre's own programme dates", Source: r.TR.Stamp(), Verified: r.TR.Confirmed}
	}
	return strings.Join(texts, " · "), r.basisOf(citation)
}

func certificateLine(t Trainer) string {
	parts := []string{"NTTC"}
	if n := strings.TrimSpace(t.NTTCNumber); n != "" {
		parts = append(parts, n)
	}
	if q := strings.TrimSpace(t.NTTCQualification); q != "" {
		parts = append(parts, "in "+q)
	}
	if !t.NTTCIssuedOn.Zero() {
		parts = append(parts, "issued "+t.NTTCIssuedOn.String())
	}
	if !t.NTTCValidUntil.Zero() {
		parts = append(parts, "valid until "+t.NTTCValidUntil.String())
	}
	return strings.Join(parts, " ")
}

// PacketGaps reports the document list.
func (r *Register) PacketGaps() ([]Gap, Coverage) {
	gaps := []Gap{}
	coverage := Coverage{Area: AreaPacket, Requirements: len(r.Packet), Checked: len(r.Packet) > 0}
	if len(r.Packet) == 0 {
		coverage.Note = "there are no documents on the list, so nothing has been checked"
		gaps = append(gaps, Gap{
			Area: AreaPacket, Severity: NoData, Ref: "packet",
			What:        "The document list is empty",
			Detail:      "Nothing was checked. Put the documents your TESDA office is asking for on the list.",
			Requirement: "the documents the office requires with the application",
			Basis:       Basis{Kind: "tool", Citation: BundleLayoutNotice},
		})
		return gaps, coverage
	}

	for _, item := range r.Packet {
		if item.State == Prepared {
			continue
		}
		gaps = append(gaps, Gap{
			Area: AreaPacket, Severity: Blocking, Ref: item.ID,
			What:        item.Title + ": not gathered",
			Detail:      "Mark it prepared once you have it, and record where the document is kept. Nothing is ever uploaded into this tool.",
			Requirement: item.Title,
			Basis:       packetBasis(item, r.PacketConfirmed),
		})
	}

	if !r.PacketConfirmed {
		starters := 0
		for _, item := range r.Packet {
			if item.Basis == "tool" {
				starters++
			}
		}
		coverage.Note = "the document list has not been checked against the office's own list"
		gaps = append(gaps, Gap{
			Area: AreaPacket, Severity: Check, Ref: "packet-confirm",
			What: "The document list has not been checked against your TESDA office's own list",
			Detail: fmt.Sprintf("%d of the %d lines are this tool's own working list, not a TESDA checklist. %s Until a named person confirms the list, every output of this tool is stamped DRAFT.",
				starters, len(r.Packet), BundleLayoutNotice),
			Requirement: "the documents the office requires with the application",
			Basis:       Basis{Kind: "tool", Citation: BundleLayoutNotice},
		})
	}
	return gaps, coverage
}

func packetBasis(item PacketItem, confirmed bool) Basis {
	if item.Basis == "tool" {
		return Basis{Kind: "tool", Citation: BundleLayoutNotice, Verified: confirmed}
	}
	return Basis{Kind: "record", Citation: "a line this centre added to its own document list", Verified: confirmed}
}

// ProgrammeGaps reports the figures the engine itself needs and the places the
// programme record contradicts the loaded TR.
func (r *Register) ProgrammeGaps(asOf Date) ([]Gap, Coverage) {
	gaps := []Gap{}
	coverage := Coverage{Area: AreaProgramme, Requirements: 4, Checked: true}
	own := Basis{Kind: "record", Citation: "the programme details recorded in this tool"}

	if r.Programme.ClassSize <= 0 {
		gaps = append(gaps, Gap{
			Area: AreaProgramme, Severity: Check, Ref: "classSize",
			What:        "The number of trainees per class is not recorded",
			Detail:      "Every per-trainee ratio in the TR's tools and equipment list is worked against this number. Without it those lines cannot be worked out at all, and this tool reports them as unsettled rather than as met.",
			Requirement: "the trainees per class the programme is applying for", Basis: own,
		})
	}
	if r.Programme.StartsOn.Zero() || r.Programme.EndsOn.Zero() {
		gaps = append(gaps, Gap{
			Area: AreaProgramme, Severity: Check, Ref: "dates",
			What:        "The programme's own dates are not both recorded",
			Detail:      "A trainer's certificate is checked against the first and last day of the programme. With no last day recorded, a certificate that lapses mid-programme cannot be found, and this tool has not looked for one.",
			Requirement: "the first and last day of the programme as applied for", Basis: own,
		})
	} else if r.Programme.EndsOn.Before(r.Programme.StartsOn) {
		gaps = append(gaps, Gap{
			Area: AreaProgramme, Severity: Check, Ref: "dates",
			What: fmt.Sprintf("The programme is recorded as ending on %s, before it starts on %s",
				r.Programme.EndsOn, r.Programme.StartsOn),
			Detail:      "Correct the dates; the certificate checks run against them.",
			Requirement: "the first and last day of the programme as applied for", Basis: own,
		})
	}
	if r.Programme.SubmitOn.Zero() {
		gaps = append(gaps, Gap{
			Area: AreaProgramme, Severity: Check, Ref: "submitOn",
			What:        "The date the packet is to be lodged is not recorded",
			Detail:      "Certificate validity is being checked against today, " + asOf.String() + ", instead. Record the intended lodging date to check against that.",
			Requirement: "the date the application is to be lodged", Basis: own,
		})
	}
	if r.TR.Loaded() && strings.TrimSpace(r.Programme.Qualification) != "" &&
		!strings.EqualFold(strings.TrimSpace(r.Programme.Qualification), strings.TrimSpace(r.TR.Qualification)) {
		gaps = append(gaps, Gap{
			Area: AreaProgramme, Severity: Check, Ref: "qualification",
			What: fmt.Sprintf("The programme is recorded as %q but the loaded TR data is for %q",
				r.Programme.Qualification, r.TR.Qualification),
			Detail:      "Every requirement in this report comes from the loaded TR. If it is the TR for a different qualification, every gap above is about the wrong document.",
			Requirement: "the qualification applied for", Basis: own,
		})
	}
	return gaps, coverage
}

// Check runs the whole engine.
func (r *Register) Check(asOf Date) Report {
	report := Report{
		AsOf:     asOf,
		TRLoaded: r.TR.Loaded(),
		TRStamp:  r.TR.Stamp(),
		DraftWhy: []string{},
		Gaps:     []Gap{},
		Coverage: []Coverage{},
	}

	if !r.TR.Loaded() {
		report.Gaps = append(report.Gaps, Gap{
			Area: AreaTR, Severity: NoData, Ref: "tr",
			What:        "No Training Regulation data is loaded",
			Detail:      "NOTHING HAS BEEN CHECKED. This tool ships no Training Regulation content and never will: a plausible wrong tools list or trainer requirement with TESDA's name near it would be worse for a centre than an empty one. Load the TR for the qualification you are registering, from your own copy of the document, and cite where each line is printed.",
			Requirement: "the Training Regulation for the qualification applied for",
			Basis:       Basis{Kind: "tool", Citation: "this tool holds no TR content"},
		})
		report.Coverage = append(report.Coverage, Coverage{Area: AreaTR, Requirements: 0, Checked: false,
			Note: "no TR data loaded"})
	} else {
		coverage := Coverage{Area: AreaTR, Requirements: len(r.TR.Competencies), Checked: len(r.TR.Competencies) > 0}
		if len(r.TR.Competencies) == 0 {
			coverage.Note = "no units of competency are loaded from the TR, so the curriculum side of the packet has nothing to be checked against"
			report.Gaps = append(report.Gaps, Gap{
				Area: AreaTR, Severity: NoData, Ref: "competencies",
				What:        "No units of competency are loaded from the TR",
				Detail:      "The curriculum in the packet is meant to cover the TR's units of competency. None are loaded, so nothing was compared.",
				Requirement: "the TR's units of competency",
				Basis:       Basis{Kind: "tr", Citation: "not loaded", Source: r.TR.Stamp()},
			})
		} else if _, missing := r.TR.TotalHours(); missing > 0 {
			coverage.Note = fmt.Sprintf("%d of %d loaded units of competency carry no nominal hours", missing, len(r.TR.Competencies))
			report.Gaps = append(report.Gaps, Gap{
				Area: AreaTR, Severity: Check, Ref: "competencies",
				What: fmt.Sprintf("%d of %d loaded units of competency have no nominal hours recorded",
					missing, len(r.TR.Competencies)),
				Detail:      "The programme's total hours are added from the units that have them, so the total is short by whatever those units carry. It is shown as a partial total and not as the programme's duration.",
				Requirement: "the nominal training hours printed against each unit of competency",
				Basis:       Basis{Kind: "tr", Citation: "the TR data loaded here", Source: r.TR.Stamp(), Verified: r.TR.Confirmed},
			})
		}
		report.Coverage = append(report.Coverage, coverage)

		if !r.TR.Confirmed {
			report.Gaps = append(report.Gaps, Gap{
				Area: AreaTR, Severity: Check, Ref: "tr-confirm",
				What:        "The loaded TR data has not been read back against the document",
				Detail:      "Every requirement in this report is only as good as what was typed in. Until a named person has read each loaded line back against the Training Regulation itself, every output of this tool is stamped DRAFT.",
				Requirement: "the Training Regulation as published",
				Basis:       Basis{Kind: "tr", Citation: "entered by hand", Source: r.TR.Stamp()},
			})
		}
	}

	for _, run := range []func() ([]Gap, Coverage){
		func() ([]Gap, Coverage) { return r.ProgrammeGaps(asOf) },
		r.EquipmentGaps,
		func() ([]Gap, Coverage) { return r.TrainerGaps(asOf) },
		r.PacketGaps,
	} {
		gaps, coverage := run()
		report.Gaps = append(report.Gaps, gaps...)
		report.Coverage = append(report.Coverage, coverage)
	}

	for _, gap := range report.Gaps {
		switch gap.Severity {
		case Blocking:
			report.Counts.Blocking++
		case Check:
			report.Counts.Check++
		case NoData:
			report.Counts.NoData++
		}
	}

	if !r.TR.Loaded() {
		report.DraftWhy = append(report.DraftWhy, "no Training Regulation data is loaded")
	} else if !r.TR.Confirmed {
		report.DraftWhy = append(report.DraftWhy, "the loaded TR data has not been read back against the document by a named person")
	}
	if !r.PacketConfirmed {
		report.DraftWhy = append(report.DraftWhy,
			"the document list has not been checked against your own TESDA office's current list")
	}
	report.Draft = len(report.DraftWhy) > 0
	report.Headline = headline(report)

	sort.SliceStable(report.Gaps, func(i, j int) bool {
		a, b := report.Gaps[i], report.Gaps[j]
		if rank(a.Severity) != rank(b.Severity) {
			return rank(a.Severity) < rank(b.Severity)
		}
		if a.Area != b.Area {
			return areaRank(a.Area) < areaRank(b.Area)
		}
		return a.Ref < b.Ref
	})
	return report
}

func rank(s Severity) int {
	switch s {
	case NoData:
		return 0
	case Blocking:
		return 1
	default:
		return 2
	}
}

func areaRank(a Area) int {
	for i, known := range []Area{AreaTR, AreaProgramme, AreaEquipment, AreaTrainers, AreaPacket} {
		if a == known {
			return i
		}
	}
	return 9
}

// headline states what was checked before it states what was found, so a short
// gap list can never be read as a clean bill of health.
func headline(report Report) string {
	if !report.TRLoaded {
		return "No Training Regulation data is loaded. Nothing has been checked — this is not a finding that there are no gaps."
	}
	checked, total := 0, 0
	for _, c := range report.Coverage {
		total++
		if c.Checked {
			checked++
		}
	}
	parts := []string{fmt.Sprintf("%d of %d areas had requirements to check against", checked, total)}
	switch {
	case report.Counts.Blocking == 1:
		parts = append(parts, "1 requirement the record does not show met")
	case report.Counts.Blocking > 1:
		parts = append(parts, fmt.Sprintf("%d requirements the record does not show met", report.Counts.Blocking))
	}
	if report.Counts.Check > 0 {
		parts = append(parts, fmt.Sprintf("%d things this tool cannot settle", report.Counts.Check))
	}
	if report.Counts.NoData > 0 {
		parts = append(parts, fmt.Sprintf("%d areas with nothing loaded to check against", report.Counts.NoData))
	}
	if report.Counts.Blocking == 0 && report.Counts.Check == 0 && report.Counts.NoData == 0 {
		parts = append(parts, "no gap found against the requirements loaded here")
	}
	return strings.Join(parts, "; ") + "."
}
