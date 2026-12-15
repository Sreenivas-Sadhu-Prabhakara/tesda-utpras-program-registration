package utpras

import (
	"encoding/json"
	"testing"
)

func TestParseQty(t *testing.T) {
	cases := []struct {
		in    string
		want  Qty
		print string
		bad   bool
	}{
		{in: "", want: 0, print: "0"},
		{in: "4", want: 4000, print: "4"},
		{in: " 11 ", want: 11000, print: "11"},
		{in: "4.5", want: 4500, print: "4.5"},
		{in: "0.250", want: 250, print: "0.25"},
		{in: "0.001", want: 1, print: "0.001"},
		{in: ".5", want: 500, print: "0.5"},
		{in: "-2.5", want: -2500, print: "-2.5"},
		{in: "0.0001", bad: true},
		{in: "two", bad: true},
		{in: "4,5", bad: true},
		{in: "1e3", bad: true},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseQty(tc.in)
			if tc.bad {
				if err == nil {
					t.Fatalf("%q was accepted as %s", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("%q: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("%q = %d thousandths, want %d", tc.in, got, tc.want)
			}
			if got.String() != tc.print {
				t.Errorf("%q printed back as %q, want %q", tc.in, got.String(), tc.print)
			}
		})
	}
}

// Tenths that a float64 cannot hold exactly must come out exact here, because a
// phantom shortfall of a thousandth of a kilo is a gap nobody can act on.
func TestQtyArithmeticIsExact(t *testing.T) {
	var total Qty
	tenth, err := ParseQty("0.1")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		total += tenth
	}
	if total != WholeQty(1) {
		t.Errorf("ten tenths = %s, want 1", total)
	}
	// A ratio line multiplies its quantity by a whole group count, which is
	// the only multiplication in the engine and is exact.
	if got := Qty(2500) * Qty(3); got.String() != "7.5" {
		t.Errorf("2.5 three times = %s, want 7.5", got)
	}
}

func TestQtyRoundTripsThroughJSON(t *testing.T) {
	type holder struct {
		Q Qty `json:"q"`
	}
	raw, err := json.Marshal(holder{Q: 2500})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"q":"2.5"}` {
		t.Fatalf("marshalled as %s — a JSON number would be read back as a float", raw)
	}
	var back holder
	if err := json.Unmarshal([]byte(`{"q":"2.5"}`), &back); err != nil || back.Q != 2500 {
		t.Fatalf("string form: %s %v", back.Q, err)
	}
	// A file written by hand may carry a bare number.
	if err := json.Unmarshal([]byte(`{"q":4}`), &back); err != nil || back.Q != 4000 {
		t.Fatalf("number form: %s %v", back.Q, err)
	}
	if err := json.Unmarshal([]byte(`{"q":"many"}`), &back); err == nil {
		t.Error("a quantity of \"many\" was accepted")
	}
}

func TestGroupsAlwaysRoundsUp(t *testing.T) {
	cases := []struct{ trainees, per, want int }{
		{0, 5, 0},
		{1, 5, 1},
		{5, 5, 1},
		{6, 5, 2},
		{19, 5, 4},
		{20, 5, 4},
		{21, 5, 5},
		{25, 1, 25},
		{25, 0, 0},
		{-3, 5, 0},
	}
	for _, tc := range cases {
		if got := Groups(tc.trainees, tc.per); got != tc.want {
			t.Errorf("Groups(%d, %d) = %d, want %d", tc.trainees, tc.per, got, tc.want)
		}
	}
}
