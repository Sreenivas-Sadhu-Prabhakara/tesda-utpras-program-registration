# TESDA UTPRAS Program Registration Assistant

A single-binary tool for a Philippine TVET centre assembling **one programme
registration packet** for TESDA's **Unified TVET Program Registration and
Accreditation System (UTPRAS)**. It answers the three questions that stall the
application, and names the requirement behind every answer.

Part of [Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/) —
free, offline tools for micro and small businesses.
**Explainer:** <https://sreenivas-sadhu-prabhakara.github.io/tesda-utpras-program-registration/>

---

## It ships no Training Regulation content, on purpose

A **Training Regulation** is a document TESDA promulgates per qualification. Its
units of competency, its list of tools, equipment and materials, and the
trainer's qualifications it requires are published, specific, and different for
every qualification. **This tool contains none of them and never will.**

An authoritative-looking wrong tools list, with TESDA's name near it, is far
worse for a centre than an empty one the registrar has to fill in. So the TR is
**yours to load, from your own copy**, and every line you load carries **your own
citation** of where in that document it is printed — see
[`trdata/README.md`](trdata/README.md). Every gap the tool raises shows that
citation.

The tool's contribution is the **engine**, and that is what is tested
exhaustively.

## What it does

- **Equipment gaps from the ratio, not the printed number.** A TR line reading
  "1 unit per 5 trainees" looks met by three units — until it is multiplied by a
  class of twenty, which needs four. The tool divides the class size by the
  ratio and **rounds up**, because a part group of trainees still needs the item.
  Quantities are exact to a thousandth of a unit; **units are never converted**,
  so a count in grams against a line in kilos is refused with an explanation
  rather than turned into a number.
- **NTTC against the whole programme.** A National TVET Trainers Certificate
  valid when the packet is lodged and lapsing in month four covers part of a
  programme and not the whole of it. A date-on-the-day check misses that; this
  does not. A certificate with no expiry recorded is **never** read as valid —
  the tool holds no validity period of its own and reads the date off the paper.
- **The registrar's reading, recorded — not the tool's.** Whether a certificate
  answers a requirement printed in a TR belongs to the registrar and to TESDA.
  The tool records which requirement each trainer was **put forward for**, who
  asserted it and when, and raises a gap for any loaded requirement with nobody
  against it.
- **Coverage, stated out loud.** Every area says how many requirements it had to
  check against and whether anything was checked. A TR with no equipment list
  loaded reports **"no TR data — nothing has been checked"**, never "no gaps".
- **DRAFT until two confirmations.** Until a named person has read every loaded
  TR line back against the document, *and* a named person has checked the
  document list against their own TESDA office's list, every output is stamped
  `DRAFT — NOT FOR SUBMISSION`, and says why.
- **A working bundle manifest.** Folder by folder: what is gathered, what is not,
  every equipment line with its count, and every gap with its basis.

## Who it's for

Owners and registrars of **private TVET and TESDA training centres in the
Philippines** — the ones without a compliance department, where the person
assembling the UTPRAS packet also teaches or runs the shop. One programme
registration at a time: one qualification, one premises, one class size, one set
of trainers.

## The named rules it works with

| Named thing | What this tool does with it |
|---|---|
| **TESDA** — Technical Education and Skills Development Authority | Named as the authority a programme is registered with. The tool is connected to no TESDA system and submits nothing. |
| **UTPRAS** — Unified TVET Program Registration and Accreditation System | Named as the process this packet is for. The tool holds no UTPRAS circular, form, fee, timeline or penalty figure, and asserts none. |
| **Training Regulations** | Loaded by the centre from its own copy, line by line, each with the centre's own citation. **No TR content ships here.** |
| **NTTC** — National TVET Trainers Certificate | Recorded from the certificate itself: number, what it is in, issued on, valid until. **No validity period is held or calculated.** |
| Which NTTC satisfies which TR requirement | **Not decided here.** The registrar asserts it; the tool records the assertion with their name and date. |
| The submission bundle layout | **This tool's own working layout** — see below. Not prescribed by TESDA. |
| The document list | Four starting lines, marked **this tool's own working list**, unverified, and yours to edit. |

### The submission bundle layout is this tool's own

> **This folder layout is this tool's own working layout, not a TESDA-prescribed
> structure. Check it, and the document list, against the UTPRAS requirements
> your own TESDA Provincial or District Office is applying today before you
> submit anything.**

Six folders that make a pile of paper findable at a counter. It lives in
**exactly one file** — [`internal/utpras/bundle.go`](internal/utpras/bundle.go)
— so that when you learn what your own office actually wants, there is one place
to change it. The same notice appears in the interface, in the manifest and on
the explainer page. Nothing in this tool implies the layout is a published spec.

## Install and run

One binary, nothing outside the Go standard library. Go 1.25 or later:

```sh
# build it once, then run the binary anywhere
go build -o tesda-utpras-program-registration .
./tesda-utpras-program-registration

# or run it straight from the source directory
go run .

# choose a different port or data file
./tesda-utpras-program-registration -addr 127.0.0.1:8273 -data ~/utpras.json

# the checks
gofmt -l .
go vet ./...
go test ./...
```

Then open <http://127.0.0.1:8080/>. It binds to the loopback address, so it is
not reachable from your network unless you deliberately change `-addr`.

Start under **Training Regulation**: fill in what the document is called and
where your copy came from, then enter the units of competency, the tools and
equipment lines and the trainer requirements from your own copy. A blank JSON
template is in [`trdata/`](trdata/) and downloadable from that tab if you would
rather type the lists in an editor.

## What it stores, and who can read it

One JSON file at the path given by `-data`, printed at startup and shown in the
interface. It holds the centre's details, the programme, the loaded TR data, the
trainers **and their NTTC numbers**, the equipment counts and the document list.
Written with owner-only permissions (`0600`) and written atomically, so an
interrupted write cannot corrupt what you already had. Back it up by copying that
one file.

**That file is readable by whoever can read it on that machine, and by nobody
else.** No certificate, curriculum or layout drawing is ever uploaded or stored:
each document holds a *reference* to where the paper is kept, in your own words,
and the tool never reads it. The downloaded manifest is named
`utpras-bundle-manifest.txt` and carries no centre or trainer name in its
filename. No name or certificate number is ever written to a log.

Nothing leaves the machine. The interface is embedded in the binary, the tool
binds to loopback, and it makes **no outbound network call of any kind** — no
account, no telemetry, no update check, no third-party script or font, and no
connection to any TESDA system.

## Scope and accuracy — what it does NOT do

- **It holds no Training Regulation content.** Not one competency unit, tools
  list or trainer requirement, for any qualification.
- **It cites no circular, memorandum or order number.** None could be stated
  with confidence, so none appears.
- **It holds no fee, processing timeline, inspection schedule or penalty
  figure.** Not one, and no placeholder that could be mistaken for one.
- **It calculates no NTTC validity period.** The expiry date comes off the
  certificate you are holding.
- **It does not know the prescribed packet structure.** The folder layout and the
  four starting document lines are this tool's own working list, labelled as such
  everywhere they appear.
- **It gives no verdict.** Nothing here says a programme can or cannot be
  registered, and nothing here makes anybody compliant, certified or eligible.
  The gaps are facts about your own record against the requirements you loaded.
- **It submits nothing and registers nothing.** It is a working aid for
  assembling one packet, and it is not legal advice.
- **It knows only what you typed in.** A requirement nobody loaded cannot produce
  a gap — which is why every area reports whether anything was checked at all.

Confirm the Training Regulation against your own copy of the document, and
confirm the document list, the bundle layout, the fees and the process with
**your own TESDA Provincial or District Office**, before you act on anything
here.

## Licence

MIT. See [LICENSE](LICENSE).
