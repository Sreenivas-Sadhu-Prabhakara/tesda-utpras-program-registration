package utpras

import (
	"strings"
	"testing"
	"time"
)

// A TR the tests load. It holds no real Training Regulation content: the
// qualification title and the item names are placeholders for a test, and the
// citations say so. The engine is what is under test here, never the data.
func testTR() TR {
	return TR{
		Qualification: "Test Qualification NC II",
		Code:          "TEST-NC-II",
		Source: Source{
			Document:    "a fixture for this tool's tests — NOT a Training Regulation",
			Reference:   "internal/utpras/gaps_test.go",
			Promulgated: "n/a, this is a test fixture",
		},
		Competencies: []Competency{
			{Code: "TQ-01", Title: "A unit of competency", Group: "core", Hours: 40, Citation: "fixture"},
		},
		Equipment: []EquipLine{{
			ID: "workstation", Item: "Workstation", Category: "equipment",
			Quantity: WholeQty(1), Unit: "unit", Per: PerTrainees, PerTrainees: 5,
			Citation: "fixture line 1",
		}},
		TrainerLines: []TrainerLine{{
			ID: "trainer-1", Text: "A trainer qualification the TR requires", Citation: "fixture trainer line",
		}},
	}
}

func loaded(t *testing.T, tr TR) *Register {
	t.Helper()
	r := New()
	if err := r.LoadTR(tr); err != nil {
		t.Fatalf("LoadTR: %v", err)
	}
	return r
}

func d(s string) Date { return MustParseDate(s) }

// gapsIn pulls the gaps of one area out of a report.
func gapsIn(report Report, area Area) []Gap {
	var out []Gap
	for _, gap := range report.Gaps {
		if gap.Area == area {
			out = append(out, gap)
		}
	}
	return out
}

func findGap(report Report, area Area, substring string) (Gap, bool) {
	for _, gap := range report.Gaps {
		if gap.Area == area && strings.Contains(gap.What, substring) {
			return gap, true
		}
	}
	return Gap{}, false
}

// ---------- the ratio arithmetic ----------

func TestRequiredQuantity(t *testing.T) {
	cases := []struct {
		name     string
		line     EquipLine
		trainees int
		want     string
		ok       bool
	}{
		{
			name:     "per class ignores the class size",
			line:     EquipLine{Quantity: WholeQty(4), Unit: "unit", Per: PerClass},
			trainees: 25, want: "4", ok: true,
		},
		{
			name:     "per class with no class size still answers",
			line:     EquipLine{Quantity: WholeQty(4), Unit: "unit", Per: PerClass},
			trainees: 0, want: "4", ok: true,
		},
		{
			name:     "an exact multiple divides cleanly",
			line:     EquipLine{Quantity: WholeQty(1), Unit: "unit", Per: PerTrainees, PerTrainees: 5},
			trainees: 25, want: "5", ok: true,
		},
		{
			name:     "a part group still needs the item: 19 at 1 per 5 is 4",
			line:     EquipLine{Quantity: WholeQty(1), Unit: "unit", Per: PerTrainees, PerTrainees: 5},
			trainees: 19, want: "4", ok: true,
		},
		{
			name:     "one trainee over the boundary adds a whole group",
			line:     EquipLine{Quantity: WholeQty(1), Unit: "unit", Per: PerTrainees, PerTrainees: 5},
			trainees: 26, want: "6", ok: true,
		},
		{
			name:     "the quantity multiplies the group count",
			line:     EquipLine{Quantity: WholeQty(3), Unit: "pc", Per: PerTrainees, PerTrainees: 10},
			trainees: 21, want: "9", ok: true,
		},
		{
			name:     "a fractional material quantity stays exact",
			line:     EquipLine{Quantity: 2500, Unit: "kg", Per: PerTrainees, PerTrainees: 5},
			trainees: 12, want: "7.5", ok: true,
		},
		{
			name:     "a ratio with no class size cannot be worked out",
			line:     EquipLine{Quantity: WholeQty(1), Unit: "unit", Per: PerTrainees, PerTrainees: 5},
			trainees: 0, ok: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, how, ok := Required(tc.line, tc.trainees)
			if ok != tc.ok {
				t.Fatalf("workable = %v, want %v", ok, tc.ok)
			}
			if !ok {
				return
			}
			if got.String() != tc.want {
				t.Errorf("required = %s, want %s", got, tc.want)
			}
			if how == "" {
				t.Error("the arithmetic was not explained; every gap shows it")
			}
		})
	}
}

// ---------- equipment gaps ----------

func TestEquipmentGaps(t *testing.T) {
	cases := []struct {
		name      string
		classSize int
		line      EquipLine
		count     *OnHand
		wantWhat  string
		wantLevel Severity
		wantNone  bool
	}{
		{
			name: "short by ratio although the printed quantity is met several times over",
			// The TR prints "1 unit per 5 trainees". The centre has three.
			// Counted against the printed number alone it looks fine; against
			// twenty trainees it is one short, and that is the whole point of
			// this tool.
			classSize: 20,
			line: EquipLine{ID: "oven", Item: "Oven", Quantity: WholeQty(1), Unit: "unit",
				Per: PerTrainees, PerTrainees: 5, Citation: "fixture"},
			count:     &OnHand{LineID: "oven", Quantity: WholeQty(3), Unit: "unit"},
			wantWhat:  "short 1 unit of 4",
			wantLevel: Blocking,
		},
		{
			name:      "enough by ratio raises nothing",
			classSize: 20,
			line: EquipLine{ID: "oven", Item: "Oven", Quantity: WholeQty(1), Unit: "unit",
				Per: PerTrainees, PerTrainees: 5, Citation: "fixture"},
			count:    &OnHand{LineID: "oven", Quantity: WholeQty(4), Unit: "unit"},
			wantNone: true,
		},
		{
			name:      "nothing counted is not the same as enough",
			classSize: 10,
			line: EquipLine{ID: "oven", Item: "Oven", Quantity: WholeQty(1), Unit: "unit",
				Per: PerClass, Citation: "fixture"},
			count:     nil,
			wantWhat:  "nothing counted against this requirement",
			wantLevel: Blocking,
		},
		{
			name:      "counted nought is a shortfall, not a silence",
			classSize: 10,
			line: EquipLine{ID: "oven", Item: "Oven", Quantity: WholeQty(2), Unit: "unit",
				Per: PerClass, Citation: "fixture"},
			count:     &OnHand{LineID: "oven", Quantity: 0, Unit: "unit"},
			wantWhat:  "short 2 unit of 2",
			wantLevel: Blocking,
		},
		{
			name:      "a different unit is never silently subtracted",
			classSize: 10,
			line: EquipLine{ID: "flour", Item: "Flour", Quantity: WholeQty(5), Unit: "kg",
				Per: PerClass, Citation: "fixture"},
			count:     &OnHand{LineID: "flour", Quantity: WholeQty(5000), Unit: "g"},
			wantWhat:  "counted in a different unit",
			wantLevel: Check,
		},
		{
			name:      "a ratio with no class size is unsettled, not met",
			classSize: 0,
			line: EquipLine{ID: "oven", Item: "Oven", Quantity: WholeQty(1), Unit: "unit",
				Per: PerTrainees, PerTrainees: 5, Citation: "fixture"},
			count:     &OnHand{LineID: "oven", Quantity: WholeQty(99), Unit: "unit"},
			wantWhat:  "the class size is needed",
			wantLevel: Check,
		},
		{
			name:      "a fractional material shortfall is exact",
			classSize: 12,
			line: EquipLine{ID: "flour", Item: "Flour", Quantity: 2500, Unit: "kg",
				Per: PerTrainees, PerTrainees: 5, Citation: "fixture"},
			count:     &OnHand{LineID: "flour", Quantity: 7250, Unit: "kg"},
			wantWhat:  "short 0.25 kg of 7.5",
			wantLevel: Blocking,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := testTR()
			tr.Equipment = []EquipLine{tc.line}
			r := loaded(t, tr)
			r.Programme.ClassSize = tc.classSize
			if tc.count != nil {
				if _, err := r.PutOnHand(*tc.count); err != nil {
					t.Fatalf("PutOnHand: %v", err)
				}
			}

			gaps, coverage := r.EquipmentGaps()
			if !coverage.Checked {
				t.Fatal("equipment coverage says nothing was checked, but a line was loaded")
			}
			if tc.wantNone {
				if len(gaps) != 0 {
					t.Fatalf("wanted no gap, got %d: %s", len(gaps), gaps[0].What)
				}
				return
			}
			if len(gaps) != 1 {
				t.Fatalf("wanted one gap, got %d", len(gaps))
			}
			gap := gaps[0]
			if !strings.Contains(gap.What, tc.wantWhat) {
				t.Errorf("gap = %q, want it to contain %q", gap.What, tc.wantWhat)
			}
			if gap.Severity != tc.wantLevel {
				t.Errorf("severity = %q, want %q", gap.Severity, tc.wantLevel)
			}
			if gap.Requirement == "" {
				t.Error("the gap does not name the requirement it came from")
			}
			if gap.Basis.Citation == "" {
				t.Error("the gap does not say where the requirement was read from")
			}
			if gap.Basis.Verified {
				t.Error("the TR has not been confirmed, so no gap from it may read as verified")
			}
		})
	}
}

// A TR with no equipment data must report that nothing was checked. Reporting
// "no gaps" here would be the most dangerous bug this tool could have.
func TestEquipmentWithNoTRDataReportsNoDataNotNoGaps(t *testing.T) {
	tr := testTR()
	tr.Equipment = nil
	r := loaded(t, tr)
	r.Programme.ClassSize = 20

	gaps, coverage := r.EquipmentGaps()
	if coverage.Checked {
		t.Fatal("coverage claims equipment was checked with no list loaded")
	}
	if coverage.Note == "" {
		t.Fatal("coverage gives no reason why nothing was checked")
	}
	if len(gaps) != 1 || gaps[0].Severity != NoData {
		t.Fatalf("wanted one nodata gap, got %#v", gaps)
	}
	if !strings.Contains(gaps[0].What, "No tools and equipment list is loaded") {
		t.Errorf("gap = %q", gaps[0].What)
	}

	report := r.Check(d("2026-06-01"))
	if report.Counts.NoData == 0 {
		t.Error("the report does not count the areas with nothing loaded")
	}
	if strings.Contains(strings.ToLower(report.Headline), "no gap found") {
		t.Errorf("headline reads as all clear with no TR equipment data: %q", report.Headline)
	}
}

// No TR at all: nothing anywhere has been checked, and the report says exactly
// that before it says anything else.
func TestNoTRLoadedChecksNothing(t *testing.T) {
	r := New()
	report := r.Check(d("2026-06-01"))

	if report.TRLoaded {
		t.Fatal("TRLoaded is true with no TR")
	}
	if !strings.Contains(report.Headline, "Nothing has been checked") {
		t.Errorf("headline = %q", report.Headline)
	}
	if !report.Draft {
		t.Error("a report with no TR data must be a draft")
	}
	gap, ok := findGap(report, AreaTR, "No Training Regulation data is loaded")
	if !ok {
		t.Fatal("no gap says the TR is missing")
	}
	if gap.Severity != NoData {
		t.Errorf("severity = %q, want %q", gap.Severity, NoData)
	}
	for _, area := range []Area{AreaEquipment, AreaTrainers} {
		for _, c := range report.Coverage {
			if c.Area == area && c.Checked {
				t.Errorf("%s claims to have been checked with no TR loaded", area)
			}
		}
	}
}

// ---------- trainer gaps ----------

func TestTrainerNTTCAgainstProgrammeDates(t *testing.T) {
	cases := []struct {
		name      string
		trainer   Trainer
		wantWhat  string
		wantLevel Severity
		wantNone  bool
	}{
		{
			name: "a certificate covering the whole programme raises nothing",
			trainer: Trainer{Name: "A Trainer", NTTCNumber: "NTTC-1",
				NTTCIssuedOn: d("2024-01-10"), NTTCValidUntil: d("2029-01-09"), Meets: []string{"trainer-1"}},
			wantNone: true,
		},
		{
			name: "a certificate that ran out before the packet date",
			trainer: Trainer{Name: "Lapsed Trainer", NTTCNumber: "NTTC-2",
				NTTCIssuedOn: d("2019-02-01"), NTTCValidUntil: d("2024-02-01"), Meets: []string{"trainer-1"}},
			wantWhat:  "ran out on 2024-02-01",
			wantLevel: Blocking,
		},
		{
			name: "valid when the packet goes in, gone before the programme ends",
			trainer: Trainer{Name: "Midway Trainer", NTTCNumber: "NTTC-3",
				NTTCIssuedOn: d("2021-09-01"), NTTCValidUntil: d("2026-09-30"), Meets: []string{"trainer-1"}},
			wantWhat:  "covers the application but not the whole programme",
			wantLevel: Blocking,
		},
		{
			name: "a certificate running out on the programme's last day covers it",
			trainer: Trainer{Name: "Exact Trainer", NTTCNumber: "NTTC-4",
				NTTCIssuedOn: d("2021-12-15"), NTTCValidUntil: d("2026-12-15"), Meets: []string{"trainer-1"}},
			wantNone: true,
		},
		{
			name: "a certificate running out on the packet date still covers that day",
			trainer: Trainer{Name: "Edge Trainer", NTTCNumber: "NTTC-5",
				NTTCIssuedOn: d("2021-06-01"), NTTCValidUntil: d("2026-06-01"), Meets: []string{"trainer-1"}},
			// Valid on the lodging date, but short of the programme's last day.
			wantWhat:  "covers the application but not the whole programme",
			wantLevel: Blocking,
		},
		{
			name: "no expiry recorded is never read as valid",
			trainer: Trainer{Name: "Undated Trainer", NTTCNumber: "NTTC-6",
				NTTCIssuedOn: d("2024-01-01"), Meets: []string{"trainer-1"}},
			wantWhat:  "no NTTC expiry date recorded",
			wantLevel: Blocking,
		},
		{
			name: "no certificate number recorded",
			trainer: Trainer{Name: "Unnumbered Trainer",
				NTTCValidUntil: d("2029-01-01"), Meets: []string{"trainer-1"}},
			wantWhat:  "no NTTC number recorded",
			wantLevel: Blocking,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := loaded(t, testTR())
			r.Programme = Programme{
				Qualification: "Test Qualification NC II", ClassSize: 20,
				SubmitOn: d("2026-06-01"), StartsOn: d("2026-07-01"), EndsOn: d("2026-12-15"),
			}
			if _, err := r.PutTrainer(tc.trainer); err != nil {
				t.Fatalf("PutTrainer: %v", err)
			}

			gaps, coverage := r.TrainerGaps(d("2026-05-01"))
			if !coverage.Checked {
				t.Fatal("trainer coverage says nothing was checked with a requirement loaded")
			}
			if tc.wantNone {
				if len(gaps) != 0 {
					t.Fatalf("wanted no gap, got %d: %s", len(gaps), gaps[0].What)
				}
				return
			}
			if len(gaps) != 1 {
				var got []string
				for _, g := range gaps {
					got = append(got, g.What)
				}
				t.Fatalf("wanted one gap, got %d: %v", len(gaps), got)
			}
			if !strings.Contains(gaps[0].What, tc.wantWhat) {
				t.Errorf("gap = %q, want it to contain %q", gaps[0].What, tc.wantWhat)
			}
			if gaps[0].Severity != tc.wantLevel {
				t.Errorf("severity = %q, want %q", gaps[0].Severity, tc.wantLevel)
			}
			if gaps[0].Requirement != "A trainer qualification the TR requires" {
				t.Errorf("the gap names the requirement as %q", gaps[0].Requirement)
			}
			if gaps[0].Basis.Citation != "fixture trainer line" {
				t.Errorf("the gap cites %q", gaps[0].Basis.Citation)
			}
		})
	}
}

func TestTrainerGapsWhenNothingIsLoadedOrNobodyIsPutForward(t *testing.T) {
	t.Run("a requirement with nobody put forward", func(t *testing.T) {
		r := loaded(t, testTR())
		r.Programme.SubmitOn = d("2026-06-01")
		gaps, _ := r.TrainerGaps(d("2026-06-01"))
		if _, ok := gapWith(gaps, "No trainer is put forward"); !ok {
			t.Fatalf("a loaded trainer requirement with nobody against it raised nothing: %#v", gaps)
		}
	})

	t.Run("a TR with no trainer requirements reports no data", func(t *testing.T) {
		tr := testTR()
		tr.TrainerLines = nil
		r := loaded(t, tr)
		gaps, coverage := r.TrainerGaps(d("2026-06-01"))
		if coverage.Checked {
			t.Fatal("coverage claims trainer requirements were checked when none are loaded")
		}
		gap, ok := gapWith(gaps, "No trainer qualification requirements are loaded")
		if !ok {
			t.Fatalf("wanted a nodata gap, got %#v", gaps)
		}
		if gap.Severity != NoData {
			t.Errorf("severity = %q, want %q", gap.Severity, NoData)
		}
	})

	t.Run("a trainer nobody matched to a requirement", func(t *testing.T) {
		r := loaded(t, testTR())
		r.Programme = Programme{ClassSize: 20, SubmitOn: d("2026-06-01"), StartsOn: d("2026-07-01"), EndsOn: d("2026-12-15")}
		if _, err := r.PutTrainer(Trainer{Name: "Unmatched", NTTCNumber: "N-9", NTTCValidUntil: d("2030-01-01")}); err != nil {
			t.Fatal(err)
		}
		gaps, _ := r.TrainerGaps(d("2026-06-01"))
		gap, ok := gapWith(gaps, "not put forward for any requirement")
		if !ok {
			t.Fatalf("an unmatched trainer raised nothing: %#v", gaps)
		}
		if gap.Severity != Check {
			t.Errorf("severity = %q, want %q — the tool does not decide this", gap.Severity, Check)
		}
	})

	t.Run("no trainers at all", func(t *testing.T) {
		r := loaded(t, testTR())
		gaps, _ := r.TrainerGaps(d("2026-06-01"))
		if _, ok := gapWith(gaps, "No trainers are on this programme's register"); !ok {
			t.Fatalf("an empty trainer register raised nothing: %#v", gaps)
		}
	})
}

func gapWith(gaps []Gap, substring string) (Gap, bool) {
	for _, gap := range gaps {
		if strings.Contains(gap.What, substring) {
			return gap, true
		}
	}
	return Gap{}, false
}

// With no lodging date recorded the certificate check falls back to today, and
// the report says it did rather than quietly using a different date.
func TestPacketDateFallsBackToTodayAndSaysSo(t *testing.T) {
	r := loaded(t, testTR())
	r.Programme = Programme{ClassSize: 5, StartsOn: d("2026-07-01"), EndsOn: d("2026-12-15")}
	if _, err := r.PutTrainer(Trainer{Name: "T", NTTCNumber: "N-1",
		NTTCValidUntil: d("2026-05-31"), Meets: []string{"trainer-1"}}); err != nil {
		t.Fatal(err)
	}
	gaps, _ := r.TrainerGaps(d("2026-06-01"))
	if _, ok := gapWith(gaps, "ran out on 2026-05-31"); !ok {
		t.Fatalf("the as-of date was not used as the packet date: %#v", gaps)
	}

	report := r.Check(d("2026-06-01"))
	if _, ok := findGap(report, AreaProgramme, "date the packet is to be lodged is not recorded"); !ok {
		t.Error("the report does not say the lodging date is missing")
	}
}

// ---------- the document packet ----------

func TestPacketGaps(t *testing.T) {
	r := loaded(t, testTR())

	gaps, coverage := r.PacketGaps()
	if !coverage.Checked {
		t.Fatal("the starting document list was not checked")
	}
	if len(gaps) != len(StarterPacket())+1 {
		t.Fatalf("wanted a gap per ungathered document plus the unconfirmed-list gap, got %d", len(gaps))
	}
	gap, ok := gapWith(gaps, "has not been checked against your TESDA office's own list")
	if !ok {
		t.Fatal("the unconfirmed document list raised nothing")
	}
	if gap.Severity != Check {
		t.Errorf("severity = %q, want %q", gap.Severity, Check)
	}
	if !strings.Contains(gap.Detail, "working list") {
		t.Error("the gap does not say the starting list is this tool's own")
	}

	// Gather everything and confirm the list; only then does the packet clear.
	for _, item := range r.Packet {
		item.State = Prepared
		item.Reference = "binders/utpras/" + item.ID + ".pdf"
		if _, err := r.PutPacketItem(item); err != nil {
			t.Fatalf("PutPacketItem: %v", err)
		}
	}
	if err := r.ConfirmPacket(true, "The Registrar", d("2026-06-01")); err != nil {
		t.Fatal(err)
	}
	gaps, _ = r.PacketGaps()
	if len(gaps) != 0 {
		t.Fatalf("wanted no packet gap once everything is gathered and confirmed, got %d: %s", len(gaps), gaps[0].What)
	}
}

func TestPreparedNeedsAReferenceAndConfirmingNeedsAName(t *testing.T) {
	r := loaded(t, testTR())
	item := r.Packet[0]
	item.State = Prepared
	if _, err := r.PutPacketItem(item); err == nil {
		t.Error("a document was marked prepared with no note of where it is kept")
	}
	if err := r.ConfirmPacket(true, "  ", d("2026-06-01")); err == nil {
		t.Error("the document list was confirmed by nobody")
	}
	if err := r.ConfirmTR(true, "", d("2026-06-01")); err == nil {
		t.Error("the TR data was confirmed by nobody")
	}
}

// ---------- the whole report ----------

func TestReportStaysDraftUntilBothConfirmations(t *testing.T) {
	r := loaded(t, testTR())
	r.Programme = Programme{Qualification: "Test Qualification NC II", ClassSize: 20,
		SubmitOn: d("2026-06-01"), StartsOn: d("2026-07-01"), EndsOn: d("2026-12-15")}

	report := r.Check(d("2026-06-01"))
	if !report.Draft || len(report.DraftWhy) != 2 {
		t.Fatalf("draft = %v for %v, want a draft for both reasons", report.Draft, report.DraftWhy)
	}

	if err := r.ConfirmTR(true, "The Registrar", d("2026-06-01")); err != nil {
		t.Fatal(err)
	}
	if report = r.Check(d("2026-06-01")); !report.Draft {
		t.Error("confirming the TR alone took the draft stamp off")
	}
	if err := r.ConfirmPacket(true, "The Registrar", d("2026-06-01")); err != nil {
		t.Fatal(err)
	}
	report = r.Check(d("2026-06-01"))
	if report.Draft {
		t.Errorf("still a draft after both confirmations: %v", report.DraftWhy)
	}
	for _, gap := range gapsIn(report, AreaEquipment) {
		if !gap.Basis.Verified {
			t.Errorf("a gap from a confirmed TR still reads as unverified: %s", gap.What)
		}
	}
}

func TestLoadingADifferentTRClearsCountsTakenAgainstTheOldOne(t *testing.T) {
	r := loaded(t, testTR())
	r.Programme.ClassSize = 10
	if _, err := r.PutOnHand(OnHand{LineID: "workstation", Quantity: WholeQty(2), Unit: "unit"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.PutTrainer(Trainer{Name: "T", NTTCNumber: "N", NTTCValidUntil: d("2030-01-01"),
		Meets: []string{"trainer-1"}}); err != nil {
		t.Fatal(err)
	}

	other := testTR()
	other.Qualification = "Another Test Qualification NC I"
	other.Code = "TEST-NC-I"
	if err := r.LoadTR(other); err != nil {
		t.Fatal(err)
	}
	if len(r.OnHand) != 0 {
		t.Error("counts taken against the old TR survived loading a different one")
	}
	if len(r.Trainers[0].Meets) != 0 {
		t.Error("a trainer is still put forward for a requirement from the old TR")
	}
	if r.TR.Confirmed {
		t.Error("the new TR data arrived already confirmed")
	}
}

func TestOrphanCountsAreReportedNotDropped(t *testing.T) {
	r := loaded(t, testTR())
	r.Programme.ClassSize = 10
	if _, err := r.PutOnHand(OnHand{LineID: "workstation", Quantity: WholeQty(2), Unit: "unit"}); err != nil {
		t.Fatal(err)
	}
	// Reload the same TR with that line gone — same qualification, so the
	// counts are kept and one of them now answers nothing.
	tr := testTR()
	tr.Equipment = []EquipLine{{ID: "bench", Item: "Bench", Quantity: WholeQty(1), Unit: "unit",
		Per: PerClass, Citation: "fixture"}}
	if err := r.LoadTR(tr); err != nil {
		t.Fatal(err)
	}
	if len(r.OrphanCounts()) != 1 {
		t.Fatalf("wanted one stranded count, got %d", len(r.OrphanCounts()))
	}
	gaps, _ := r.EquipmentGaps()
	if _, ok := gapWith(gaps, "no longer has"); !ok {
		t.Errorf("the stranded count was not reported: %#v", gaps)
	}
}

func TestCountAgainstAnUnknownLineIsRefused(t *testing.T) {
	r := loaded(t, testTR())
	if _, err := r.PutOnHand(OnHand{LineID: "nothing-like-it", Quantity: WholeQty(1), Unit: "unit"}); err == nil {
		t.Error("a count was accepted against a line the TR does not have")
	}
}

func TestQualificationMismatchIsRaised(t *testing.T) {
	r := loaded(t, testTR())
	r.Programme.Qualification = "Something Else NC III"
	report := r.Check(d("2026-06-01"))
	if _, ok := findGap(report, AreaProgramme, "but the loaded TR data is for"); !ok {
		t.Error("the programme and the loaded TR name different qualifications and nothing was said")
	}
}

func TestTRValidation(t *testing.T) {
	cases := []struct {
		name string
		edit func(*TR)
	}{
		{"no qualification", func(tr *TR) { tr.Qualification = "" }},
		{"no source document", func(tr *TR) { tr.Source.Document = "" }},
		{"no source reference", func(tr *TR) { tr.Source.Reference = "" }},
		{"an equipment line with no item", func(tr *TR) { tr.Equipment[0].Item = "" }},
		{"a quantity of nought", func(tr *TR) { tr.Equipment[0].Quantity = 0 }},
		{"a ratio with no denominator", func(tr *TR) { tr.Equipment[0].PerTrainees = 0 }},
		{"a per nobody understands", func(tr *TR) { tr.Equipment[0].Per = "per fortnight" }},
		{"a trainer line with no text", func(tr *TR) { tr.TrainerLines[0].Text = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := testTR()
			tc.edit(&tr)
			if err := tr.Validate(); err == nil {
				t.Error("validate accepted it")
			}
		})
	}

	t.Run("the stamp names the source and the unconfirmed state", func(t *testing.T) {
		tr := testTR()
		if err := tr.Validate(); err != nil {
			t.Fatal(err)
		}
		stamp := tr.Stamp()
		if !strings.Contains(stamp, tr.Source.Reference) || !strings.Contains(stamp, "NOT yet read back") {
			t.Errorf("stamp = %q", stamp)
		}
	})
}

func TestTotalHoursSeparatesMissingFromZero(t *testing.T) {
	tr := testTR()
	tr.Competencies = append(tr.Competencies,
		Competency{Code: "TQ-02", Title: "Another unit", Hours: 0},
		Competency{Code: "TQ-03", Title: "A third unit", Hours: 20})
	hours, missing := tr.TotalHours()
	if hours != 60 || missing != 1 {
		t.Errorf("hours = %d, missing = %d, want 60 and 1", hours, missing)
	}

	r := loaded(t, tr)
	report := r.Check(d("2026-06-01"))
	if _, ok := findGap(report, AreaTR, "have no nominal hours recorded"); !ok {
		t.Error("a unit with no hours was added in silently")
	}
}

// The expiry edge the whole trainer check turns on: a certificate is valid
// through the whole of the day printed on it.
func TestCertificateIsValidThroughItsLastDay(t *testing.T) {
	for _, tc := range []struct {
		validUntil, packetDay string
		wantGap               bool
	}{
		{"2026-06-01", "2026-06-01", false},
		{"2026-05-31", "2026-06-01", true},
		{"2026-06-02", "2026-06-01", false},
	} {
		t.Run(tc.validUntil+" against "+tc.packetDay, func(t *testing.T) {
			r := loaded(t, testTR())
			r.Programme = Programme{ClassSize: 5, SubmitOn: d(tc.packetDay)}
			if _, err := r.PutTrainer(Trainer{Name: "T", NTTCNumber: "N-1",
				NTTCValidUntil: d(tc.validUntil), Meets: []string{"trainer-1"}}); err != nil {
				t.Fatal(err)
			}
			gaps, _ := r.TrainerGaps(d(tc.packetDay))
			_, found := gapWith(gaps, "ran out on")
			if found != tc.wantGap {
				t.Errorf("expired gap = %v, want %v", found, tc.wantGap)
			}
		})
	}
}

func TestTrainerWithExpiryBeforeIssueIsRefused(t *testing.T) {
	r := loaded(t, testTR())
	if _, err := r.PutTrainer(Trainer{Name: "Backwards", NTTCNumber: "N",
		NTTCIssuedOn: d("2026-01-01"), NTTCValidUntil: d("2025-01-01")}); err == nil {
		t.Error("a certificate that runs out before it was issued was accepted")
	}
}

func TestDateHelpersThisToolRelyOn(t *testing.T) {
	if got := DaysBetween(d("2026-02-28"), d("2026-03-01")); got != 1 {
		t.Errorf("2026 is not a leap year: DaysBetween = %d, want 1", got)
	}
	if got := DaysBetween(d("2028-02-28"), d("2028-03-01")); got != 2 {
		t.Errorf("2028 is a leap year: DaysBetween = %d, want 2", got)
	}
	if _, err := ParseDate("2027-02-29"); err == nil {
		t.Error("29 February 2027 does not exist and was accepted")
	}
	if got := AddDays(d("2026-12-31"), 1); !got.Equal(NewDate(2027, time.January, 1)) {
		t.Errorf("AddDays over a year end = %s", got)
	}
	if !(Date{}).Zero() {
		t.Error("the zero date does not report itself as unset")
	}
}
