package model

import (
	"reflect"
	"slices"
	"strings"
	"time"
)

// PromotionPin identifies immutable artifacts, including their metadata and
// provenance. The model author field alone cannot authenticate an owner.
type PromotionPin struct {
	Ref            string `json:"ref"`
	ID             string `json:"id"`
	Head           string `json:"head"`
	MetadataDigest string `json:"metadataDigest"`
}

func frozenChild(area, ref, kind string, parent Artifact, after time.Time) (Artifact, PromotionPin, error) {
	v, err := Validate(area, ref)
	if err != nil {
		return Artifact{}, PromotionPin{}, err
	}
	a := *v.Source.Artifact
	n := len(parent.Ledger)
	if a.Kind != kind || ref != kind+":"+a.Name || a.BaseRelease != parent.BaseRelease ||
		a.Digest != parent.Digest || v.Source.LiveDigest != a.Digest || len(a.Ledger) != n+1 ||
		!reflect.DeepEqual(a.Ledger[:n], strip(parent.Ledger)) || a.Ledger[n].Kind != kind ||
		!slices.Equal(a.Ledger[n].Parents, []string{parent.Head}) || !slices.Equal(a.Validation, v.Targets) {
		return Artifact{}, PromotionPin{}, fail("conflict", "frozen artifact is not the exact validated child of "+parent.Head)
	}
	at, err := time.Parse(time.RFC3339Nano, a.Ledger[n].At)
	if err != nil || at.Before(after) {
		return Artifact{}, PromotionPin{}, fail("stale", "promotion predates its prerequisite")
	}
	return a, PromotionPin{ref, a.ID, a.Head, a.MetadataDigest}, nil
}

// CheckPromotion observes existing provider operations. It never freezes,
// promotes or recovers a model on behalf of the caller.
func CheckPromotion(area string, work Artifact, candidateRef, releaseRef, evidence string, verifiedAt, acceptedAt time.Time) (PromotionPin, PromotionPin, error) {
	var empty PromotionPin
	if work.Kind != "work" || work.Head == "" || len(work.Ledger) == 0 {
		return empty, empty, fail("arguments", "validated WORK required")
	}
	c, cp, err := frozenChild(area, candidateRef, "candidate", work, verifiedAt)
	if err != nil {
		return empty, empty, err
	}
	if releaseRef == "" {
		return cp, empty, nil
	}
	at, _ := time.Parse(time.RFC3339Nano, c.Ledger[len(c.Ledger)-1].At)
	if acceptedAt.After(at) {
		at = acceptedAt
	}
	r, rp, err := frozenChild(area, releaseRef, "release", c, at)
	if err != nil {
		return empty, empty, err
	}
	parts := strings.SplitN(evidence, ":", 3)
	if r.AcceptedBy == "" || r.Evidence != evidence || len(parts) != 3 || parts[0] != "verified" || !hashRE.MatchString(parts[1]) || strings.TrimSpace(parts[2]) == "" || r.Predecessor != work.BaseRelease {
		return empty, empty, fail("conflict", "accepted RELEASE with exact verified code evidence and predecessor required")
	}
	head, err := latest(area)
	if err != nil {
		return empty, empty, err
	}
	if head != releaseRef {
		return empty, empty, fail("stale", "RELEASE is not the current accepted head")
	}
	rs, err := releases(area)
	if err != nil {
		return empty, empty, err
	}
	// A missing ancestor must not turn a disconnected release into a valid head.
	byID := map[string]Artifact{}
	for _, item := range rs {
		byID[item.ID] = item
	}
	for id := r.ID; id != ""; {
		item, ok := byID[id]
		if !ok {
			return empty, empty, fail("integrity", "missing or cyclic release ancestry")
		}
		delete(byID, id)
		if item.Predecessor != "" {
			prev, ok := byID[item.Predecessor]
			if !ok || len(item.Ledger) <= len(prev.Ledger) || !reflect.DeepEqual(item.Ledger[:len(prev.Ledger)], strip(prev.Ledger)) {
				return empty, empty, fail("integrity", "release history differs from predecessor")
			}
		}
		id = item.Predecessor
	}
	if len(byID) > 0 {
		return empty, empty, fail("ambiguous", "disconnected release history")
	}
	if err = validationRecovery(area); err != nil {
		return empty, empty, err
	}
	return cp, rp, nil
}
