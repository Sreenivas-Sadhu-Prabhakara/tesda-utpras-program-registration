# Training Regulation data — yours to own, and empty on purpose

**This folder ships no Training Regulation content, and it never will.**

A TESDA Training Regulation is a published document, promulgated per
qualification. Its units of competency, its list of tools, equipment and
materials, and the trainer's qualifications it requires are specific to that
qualification and are printed in that document. They are not something a program
should recall and hand back to you.

An authoritative-looking wrong tools list, with TESDA's name near it, is far
worse for a training centre than an empty file the registrar has to fill in: the
empty file costs an afternoon with the document, the wrong list costs a
rejection, or worse, a programme delivered short of what it was registered on.

So the Training Regulation is **yours to load, from your own copy**, and every
line you load carries **your own citation** of where in that document it is
printed. The tool then reports gaps against what you loaded, and names the line
each gap came from. Nothing in this tool asserts what any TR requires.

## How to fill it in

1. Get your copy of the Training Regulation for the qualification you are
   registering, from your TESDA Provincial or District Office or from TESDA's
   own published copy.
2. Either fill the form in the **Training Regulation** tab of the tool — the
   quickest path, no JSON involved — or copy
   `TEMPLATE-training-regulation.json`, fill it in, and load the file in that
   same tab.
3. Fill in `source`: what the document is called, where your copy came from, and
   the date printed on it. **The file will not load without the document name and
   the reference** — a requirements list with no stated source is a list nobody
   can check.
4. Delete every line marked `EXAMPLE`. They are placeholders showing the shape
   of a line. They are not TR content and they are not anybody's requirements.
5. For each item in the TR's tools, equipment and materials list, record whether
   the quantity is written **against the class as a whole** (`"per": "class"`)
   or **as a ratio against a number of trainees** (`"per": "trainees"` with
   `"perTrainees": 5` for "one per five trainees"). This distinction is the one
   that decides whether your shop is short: a ratio line's printed quantity is
   small and looks met until it is multiplied by your class size.
6. Copy each trainer qualification requirement **word for word** into
   `trainerLines`. The tool does not interpret them; it records which trainer
   your registrar puts forward for each one, with their name against it.
7. In the tool, have a named person **read every loaded line back against the
   document** and confirm it. Until they do, every output of the tool is stamped
   **DRAFT**.

## Quantities

Quantities are held as exact decimals to a thousandth of a unit — `"4"`,
`"2.5"`, `"0.250"` — never as binary floating point, so a reconciliation comes
out the same every time it is run. The unit is your own word for what is counted
(`unit`, `pc`, `set`, `kg`) and **nothing is ever converted between units**: if
you count in grams against a TR line in kilos, the tool refuses to subtract one
from the other and tells you so, instead of producing a number.

## Keeping more than one

Keep one file per qualification you register, named for the qualification, and
load whichever one you are working on. Loading the TR for a different
qualification clears the equipment counts taken against the old one, because a
count against a line that is no longer there is a number nobody can trace.
