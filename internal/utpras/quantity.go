package utpras

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Qty is a quantity of a tool, item of equipment or training material, held as
// an exact integer count of thousandths of the unit.
//
// A tools-and-equipment list is reconciled item by item by an inspector, so the
// arithmetic here has to come out the same every time it is run. Binary
// floating point does not: 0.1 kg three times over is not 0.3 kg in a float64,
// and a shortfall of a thousandth of a kilo that only appears on some machines
// is worse than no answer at all. Whole units — eleven ovens, four fire
// extinguishers — are the common case and are exact here too.
//
// The unit itself ("unit", "pc", "kg", "set") is the operator's own word,
// carried beside the number and never converted. This tool does not know that a
// kilo is a thousand grams and does not try: it reconciles like against like
// and says so when the units do not match.
type Qty int64

// Milli is the scale: 1 unit is 1000 Qty.
const Milli = 1000

// WholeQty builds a quantity from a whole number of units.
func WholeQty(units int64) Qty { return Qty(units * Milli) }

// ParseQty reads a decimal quantity — "4", "4.5", "0.250" — into thousandths.
// It refuses anything it cannot hold exactly rather than rounding silently,
// because a quantity that was quietly altered on the way in is the kind of
// error nobody finds.
func ParseQty(raw string) (Qty, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return 0, nil
	}
	neg := strings.HasPrefix(text, "-")
	text = strings.TrimPrefix(text, "-")
	whole, frac, hasFrac := strings.Cut(text, ".")
	if whole == "" {
		whole = "0"
	}
	units, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || units > 1_000_000_000 {
		return 0, fmt.Errorf("%q is not a quantity", raw)
	}
	var thousandths int64
	if hasFrac {
		if len(frac) > 3 {
			return 0, fmt.Errorf("%q is finer than a thousandth of a unit, which this tool does not hold", raw)
		}
		padded := frac + strings.Repeat("0", 3-len(frac))
		thousandths, err = strconv.ParseInt(padded, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%q is not a quantity", raw)
		}
	}
	total := Qty(units*Milli + thousandths)
	if neg {
		total = -total
	}
	return total, nil
}

// String renders the quantity as a decimal with no trailing zeroes, so a whole
// number of ovens reads "4" and not "4.000".
func (q Qty) String() string {
	sign := ""
	n := int64(q)
	if n < 0 {
		sign, n = "-", -n
	}
	whole := n / Milli
	frac := n % Milli
	if frac == 0 {
		return sign + strconv.FormatInt(whole, 10)
	}
	text := fmt.Sprintf("%03d", frac)
	return sign + strconv.FormatInt(whole, 10) + "." + strings.TrimRight(text, "0")
}

// MarshalJSON writes the quantity as a decimal string. A JSON number would be
// read back as a float by every client that touches it, which is the problem
// this type exists to avoid.
func (q Qty) MarshalJSON() ([]byte, error) { return json.Marshal(q.String()) }

// UnmarshalJSON accepts the decimal string, and also a bare JSON number for a
// file written by hand.
func (q *Qty) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		parsed, err := ParseQty(text)
		if err != nil {
			return err
		}
		*q = parsed
		return nil
	}
	parsed, err := ParseQty(strings.TrimSpace(string(raw)))
	if err != nil {
		return fmt.Errorf("could not read a quantity from %s", string(raw))
	}
	*q = parsed
	return nil
}

// Groups is how many groups of size "per" it takes to cover n trainees, which
// is a division that always rounds up: nineteen trainees at one group of five
// to a workstation need four workstations, not three and four fifths. A part
// group is still a group — the twentieth trainee cannot share a nineteenth of
// an oven.
//
// Rounding up is the only safe direction for a requirement: rounding down
// understates what the centre has to have, which is exactly the error this tool
// exists to catch.
func Groups(trainees, per int) int {
	if trainees <= 0 || per <= 0 {
		return 0
	}
	return (trainees + per - 1) / per
}
