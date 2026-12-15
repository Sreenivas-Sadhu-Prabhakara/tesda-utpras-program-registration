package utpras

import (
	"strings"
	"testing"
)

// flat collapses the manifest's line wrapping, so a test can look for a
// sentence without caring where the 78-column wrap fell.
func flat(text string) string { return strings.Join(strings.Fields(text), " ") }

func manifestOf(t *testing.T, r *Register, asOf Date) string {
	t.Helper()
	var sb strings.Builder
	if err := WriteManifest(&sb, r, r.Check(asOf)); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}
	return sb.String()
}

func TestManifestStampsDraftAndOwnsItsLayout(t *testing.T) {
	r := loaded(t, testTR())
	r.Centre = Centre{Name: "A Centre", Address: "Somewhere", Office: "a TESDA office", Registrar: "The Registrar"}
	r.Programme = Programme{Qualification: "Test Qualification NC II", ClassSize: 20,
		SubmitOn: d("2026-06-01"), StartsOn: d("2026-07-01"), EndsOn: d("2026-12-15")}

	text := flat(manifestOf(t, r, d("2026-06-01")))
	for _, want := range []string{
		"DRAFT — NOT FOR SUBMISSION",
		flat(BundleLayoutNotice),
		"04-tools-equipment",
		"Workstation",
		"NOTHING COUNTED against this line",
		"fixture line 1",
		"UNVERIFIED",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the manifest does not carry %q", want)
		}
	}
	if strings.Contains(text, "CONFIRMED BY THE CENTRE") {
		t.Error("an unconfirmed manifest claims to be confirmed")
	}
}

func TestManifestSaysWhatWasNotChecked(t *testing.T) {
	tr := testTR()
	tr.Equipment = nil
	tr.TrainerLines = nil
	r := loaded(t, tr)
	r.Programme.ClassSize = 20

	text := manifestOf(t, r, d("2026-06-01"))
	if !strings.Contains(text, "NOT CHECKED") {
		t.Error("the manifest does not say which areas were not checked")
	}
	if !strings.Contains(text, "NOTHING was compared") {
		t.Error("the manifest does not say the equipment list was never compared")
	}
	if strings.Contains(text, "No gap was found") {
		t.Error("a manifest with nothing loaded reads as a clean bill of health")
	}
}

func TestManifestWithNoTRLoadedLeadsWithIt(t *testing.T) {
	text := manifestOf(t, New(), d("2026-06-01"))
	if !strings.Contains(text, "no Training Regulation data loaded") {
		t.Error("the manifest does not say there is no TR")
	}
	if !strings.Contains(text, "NOTHING HAS BEEN CHECKED") {
		t.Error("the manifest does not say nothing was checked")
	}
}

func TestManifestClearsTheDraftStampOnceBothAreConfirmed(t *testing.T) {
	r := loaded(t, testTR())
	r.Programme = Programme{Qualification: "Test Qualification NC II", ClassSize: 5,
		SubmitOn: d("2026-06-01"), StartsOn: d("2026-07-01"), EndsOn: d("2026-12-15")}
	if err := r.ConfirmTR(true, "The Registrar", d("2026-06-01")); err != nil {
		t.Fatal(err)
	}
	if err := r.ConfirmPacket(true, "The Registrar", d("2026-06-01")); err != nil {
		t.Fatal(err)
	}

	text := manifestOf(t, r, d("2026-06-01"))
	if !strings.Contains(text, "CONFIRMED BY THE CENTRE") {
		t.Error("the draft stamp did not clear after both confirmations")
	}
	// The layout notice is never conditional: the layout is this tool's own
	// whatever the centre has confirmed about the document list.
	if !strings.Contains(flat(text), flat(BundleLayoutNotice)) {
		t.Error("the layout notice came off with the draft stamp")
	}
}

func TestDocumentLinesAreFiledInTheLayout(t *testing.T) {
	r := loaded(t, testTR())
	if _, err := r.PutPacketItem(PacketItem{
		Title: "A sworn statement the office asked for", Folder: "01-application",
		State: Prepared, Reference: "binders/utpras/statement.pdf", PreparedBy: "The Registrar",
		PreparedOn: d("2026-05-20"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.PutPacketItem(PacketItem{Title: "Somewhere else", Folder: "99-nowhere"}); err == nil {
		t.Error("a document was filed in a folder this layout does not have")
	}

	text := manifestOf(t, r, d("2026-06-01"))
	application := text[strings.Index(text, "01-application/"):strings.Index(text, "02-curriculum/")]
	if !strings.Contains(application, "A sworn statement") {
		t.Errorf("the document was not filed under 01-application:\n%s", application)
	}
	if !strings.Contains(application, "binders/utpras/statement.pdf") {
		t.Error("the manifest does not say where the prepared document is kept")
	}
	if !strings.Contains(application, "added by this centre") {
		t.Error("a line the centre added is not marked as theirs")
	}
}

func TestEveryLayoutFolderIsKnownToItsOwnChecker(t *testing.T) {
	for _, folder := range BundleLayout() {
		if !KnownFolder(folder.Path) {
			t.Errorf("%q is in the layout but KnownFolder says otherwise", folder.Path)
		}
	}
	if KnownFolder("07-invented") {
		t.Error("KnownFolder accepted a folder that is not in the layout")
	}
	if !KnownFolder(DefaultFolder) {
		t.Error("the default folder is not in the layout")
	}
}
