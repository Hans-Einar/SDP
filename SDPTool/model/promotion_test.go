package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCheckPromotionRequiresExactVerifiedLineage(t *testing.T) {
	area := t.TempDir()
	releaseFixture(t, area)
	// Identical bytes from a sibling WORK are insufficient.
	a, e := CreateWork(area, "First", "", false)
	must(t, e)
	b, e := CreateWork(area, "Second", "", false)
	must(t, e)
	_, e = Freeze(area, "candidate", "Review", "work:First", "")
	must(t, e)
	proof := "verified:" + strings.Repeat("a", 64) + ":checks.json"
	_, e = Freeze(area, "release", "0.2.0", "candidate:Review", proof)
	must(t, e)
	check := func(w Artifact, evidence string, after time.Time) error {
		_, _, err := CheckPromotion(area, w, "candidate:Review", "release:0.2.0", evidence, after, time.Time{})
		return err
	}
	must(t, check(*a.Artifact, proof, time.Time{}))
	if check(*b.Artifact, proof, time.Time{}) == nil || check(*a.Artifact, proof+"x", time.Time{}) == nil || check(*a.Artifact, proof, time.Now().Add(time.Hour)) == nil {
		t.Fatal("wrong ancestry, evidence or ordering accepted")
	}
	next, e := CreateWork(area, "Next", "", false)
	must(t, e)
	_, e = Freeze(area, "candidate", "Next", "work:Next", "")
	must(t, e)
	_, e = Freeze(area, "release", "0.3.0", "candidate:Next", "model-only")
	must(t, e)
	if check(*a.Artifact, proof, time.Time{}) == nil {
		t.Fatal("superseded release")
	}
	if _, _, e = CheckPromotion(area, *next.Artifact, "candidate:Next", "release:0.3.0", "model-only", time.Time{}, time.Time{}); e == nil {
		t.Fatal("model-only evidence accepted")
	}
}

func TestCombinedWorkChecksSemanticConflicts(t *testing.T) {
	area := t.TempDir()
	dir := initial(t, area, "Base")
	write := func(dir, name, src string) {
		must(t, os.WriteFile(filepath.Join(dir, name), []byte("language design-core version 0.6.\n"+src+"\n"), 0600))
	}
	write(dir, "System.design", "system Example.\nincludes \"Left.design\".\nincludes \"Right.design\".\nExample contains Core.")
	write(dir, "Left.design", "unit Core.")
	write(dir, "Right.design", "unit Other.")
	_, e := Freeze(area, "candidate", "Base", "work:Base", "")
	must(t, e)
	_, e = Freeze(area, "release", "0.1.0", "candidate:Base", "model-only")
	must(t, e)
	for _, side := range []string{"Left", "Right"} {
		w, err := CreateWork(area, side, "", false)
		must(t, err)
		body := "unit Core."
		if side == "Right" {
			body = "unit Other."
		}
		write(w.Path, side+".design", body+"\nunit Shared.")
		_, err = Commit(area, "work:"+side, "Introduce new unit", false)
		must(t, err)
		_, err = Validate(area, "work:"+side)
		must(t, err)
	}
	merged, e := Merge(area, "work:Left", "work:Right", "Combined")
	must(t, e)
	if merged.Status != "clean" {
		t.Fatal("expected a textual merge")
	}
	if _, e = Validate(area, "work:Combined"); e == nil {
		t.Fatal("duplicate unit passed semantic check")
	}
	if _, e = Freeze(area, "candidate", "Bad", "work:Combined", ""); e == nil {
		t.Fatal("invalid model submitted")
	}
}
