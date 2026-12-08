package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sreenivas-sadhu-prabhakara/posh-act-compliance-box/internal/posh"
)

func tempStore(t *testing.T) *Store {
	t.Helper()
	store, err := OpenStore(filepath.Join(t.TempDir(), "register.json"))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestOpenStoreLeavesNoFileBehindUntilSomethingIsSaved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "register.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("opening the store created the data file")
	}
	store.Read(func(r *posh.Register) {
		if len(r.Cases) != 0 || r.Params.InquiryDays != 90 {
			t.Error("a fresh register is not empty with the Act's own figures")
		}
	})
}

func TestSavedFileIsReadableOnlyByItsOwner(t *testing.T) {
	// The whole of this tool's contribution to section 16 is this file mode.
	// If it regresses, a confidential register becomes world-readable in a
	// shared home directory and nobody finds out.
	store := tempStore(t)
	if err := store.Write(func(r *posh.Register) error {
		r.Workplace.Name = "Kaveri Textiles Private Limited"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("the data file is mode %04o, want 0600", mode)
	}
}

func TestSaveNarrowsAFileThatWasLeftWideOpen(t *testing.T) {
	// A file restored from a backup, or copied off a pen drive, can arrive
	// with any mode at all. Saving must narrow it rather than inherit it.
	store := tempStore(t)
	if err := store.Write(func(r *posh.Register) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(store.Path(), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.Write(func(r *posh.Register) error {
		r.Workplace.Workers = 46
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("the data file is mode %04o after a save, want 0600", mode)
	}
}

func TestWriteRollsBackNothingButSavesNothingOnFailure(t *testing.T) {
	store := tempStore(t)
	if err := store.Write(func(r *posh.Register) error {
		return r.PutCase(posh.Case{Ref: "IC/2026/01", ReceivedOn: posh.MustParseDate("2026-03-02")})
	}); err != nil {
		t.Fatal(err)
	}

	// A rejected edit must not reach the file. The domain validates before it
	// touches a row, so memory is untouched too.
	err := store.Write(func(r *posh.Register) error {
		return r.PutCase(posh.Case{Ref: "IC/2026/02"}) // no date of receipt
	})
	if err == nil {
		t.Fatal("a case with no date of receipt was saved")
	}
	raw, readErr := os.ReadFile(store.Path())
	if readErr != nil {
		t.Fatal(readErr)
	}
	if strings.Contains(string(raw), "IC/2026/02") {
		t.Error("the rejected case reached the data file")
	}
	store.Read(func(r *posh.Register) {
		if len(r.Cases) != 1 {
			t.Errorf("%d cases in memory after a rejected edit", len(r.Cases))
		}
	})
}

func TestReopeningReadsBackWhatWasSaved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "register.json")
	first, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Write(func(r *posh.Register) error {
		r.Workplace = posh.Workplace{Name: "Kaveri Textiles Private Limited", Workers: 46, District: "Mysuru"}
		r.Params.InquiryDays = 120
		if err := r.PutMember(posh.Member{
			Name: "Asha Rao", Role: posh.PresidingOfficer, Woman: true,
			NominatedOn: posh.MustParseDate("2026-01-01"),
		}); err != nil {
			return err
		}
		return r.PutCase(posh.Case{Ref: "IC/2026/01", ReceivedOn: posh.MustParseDate("2026-03-02")})
	}); err != nil {
		t.Fatal(err)
	}

	second, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	second.Read(func(r *posh.Register) {
		if r.Workplace.Name != "Kaveri Textiles Private Limited" || r.Workplace.Workers != 46 {
			t.Errorf("the workplace came back as %+v", r.Workplace)
		}
		if r.Params.InquiryDays != 120 {
			t.Errorf("an amended inquiry period came back as %d", r.Params.InquiryDays)
		}
		if len(r.Members) != 1 || len(r.Cases) != 1 {
			t.Errorf("%d Members and %d cases came back", len(r.Members), len(r.Cases))
		}
		if r.Cases[0].ReceivedOn != posh.MustParseDate("2026-03-02") {
			t.Errorf("the date of receipt came back as %s", r.Cases[0].ReceivedOn)
		}
	})
}

func TestOpenStoreRefusesRubbishRatherThanStartingEmpty(t *testing.T) {
	// Starting empty over an unreadable file would look like the register had
	// been lost, and the next save would overwrite it for real.
	dir := t.TempDir()
	path := filepath.Join(dir, "register.json")
	if err := os.WriteFile(path, []byte("this is not JSON"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(path); err == nil {
		t.Fatal("a data file that is not JSON was opened as an empty register")
	}

	// An empty file, on the other hand, is what an interrupted first save
	// leaves, and starting from it is right.
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(path); err != nil {
		t.Errorf("an empty data file was refused: %v", err)
	}
}

func TestNoTemporaryFilesSurviveASave(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "register.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := store.Write(func(r *posh.Register) error {
			r.Workplace.Workers = 40 + i
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp-") {
			t.Errorf("a temporary file survived a save: %s", entry.Name())
		}
	}
	if len(entries) != 1 {
		t.Errorf("%d files in the data directory, want 1", len(entries))
	}
}

func TestSavedFileIsReadableJSON(t *testing.T) {
	store := tempStore(t)
	if err := store.Write(func(r *posh.Register) error {
		r.Workplace.Name = "Kaveri Textiles Private Limited"
		return r.PutAwareness(posh.Awareness{On: posh.MustParseDate("2026-02-10"), Kind: "All-staff workshop", Participants: 42})
	}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	var back posh.Register
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("the file this tool wrote is not valid JSON: %v", err)
	}
	if len(back.Awareness) != 1 {
		t.Errorf("%d awareness entries came back", len(back.Awareness))
	}
}
