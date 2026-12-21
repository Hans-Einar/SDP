package governance

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/Hans-Einar/SDP/SDPTool/model"
	"github.com/Hans-Einar/SDP/SDPTool/projecthistory"
)

type SessionModelRequest struct {
	Schema           string `json:"schema"`
	InstanceID       string `json:"instanceId"`
	ExpectedRevision uint64 `json:"expectedRevision"`
	CandidateRef     string `json:"candidateRef,omitempty"`
	ReleaseRef       string `json:"releaseRef,omitempty"`
}
type SessionModelRelease struct {
	DesignRevision string             `json:"designRevision"`
	Candidate      model.PromotionPin `json:"candidate"`
	Release        model.PromotionPin `json:"release"`
	Predecessor    string             `json:"predecessor"`
	Evidence       string             `json:"evidence"`
}
type SessionModelContext struct {
	Schema       string               `json:"schema"`
	Operation    string               `json:"operation"`
	InstanceID   string               `json:"instanceId"`
	Revision     uint64               `json:"revision"`
	ModelArea    string               `json:"modelArea"`
	WorkRef      string               `json:"workRef"`
	CodeDigest   string               `json:"codeDigest"`
	Checks       string               `json:"checks"`
	Candidate    *model.PromotionPin  `json:"candidate,omitempty"`
	ModelRelease *SessionModelRelease `json:"modelRelease,omitempty"`
}

func modelEvidence(i SessionInstance) string {
	return "verified:" + i.Work[2].Evidence.Request.Candidate.Digest + ":" + workPath(i.Work[2])
}

func validPromotionPin(pin model.PromotionPin, kind string) bool {
	return strings.HasPrefix(pin.Ref, kind+":") && len(pin.Ref) <= 256 && uuidPattern.MatchString(pin.ID) && pin.Head == pin.ID+":00000" && digestPattern.MatchString(pin.MetadataDigest)
}

// A Blueprint can be required for orientation even when the selected
// work preserves design. Only an assessed design change needs promotion.
func requiresModelRelease(i SessionInstance) bool {
	d := latestDesign(i)
	return d != nil && d.Basis.Assessment.DesignImpact == "changed"
}

func validModelDisposition(i SessionInstance, release *SessionModelRelease) bool {
	d := latestDesign(i)
	if !requiresModelRelease(i) {
		return release == nil
	}
	if release == nil {
		return false
	}
	if selectedSessionStep(i).OwnerAcceptance == "required" {
		g := latestOwnerGate(i)
		if g == nil || g.Request.ModelCandidate == nil || *g.Request.ModelCandidate != release.Candidate {
			return false
		}
	}
	return validPromotionPin(release.Candidate, "candidate") && validPromotionPin(release.Release, "release") && release.DesignRevision == d.Decision.ReviewRevision &&
		release.Predecessor == d.Basis.Work.Source.Artifact.BaseRelease && release.Evidence == modelEvidence(i)
}

func (s *Service) modelPromotion(i SessionInstance, candidate, release string) (SessionModelRelease, error) {
	d := latestDesign(i)
	work := d.Basis.Work.Source.Artifact
	v := SessionModelRelease{DesignRevision: d.Decision.ReviewRevision, Predecessor: work.BaseRelease, Evidence: modelEvidence(i)}
	verified, err := time.Parse(time.RFC3339Nano, i.Work[2].Effects.CreatedAt)
	if err != nil {
		return v, fail("reconciliation_required", "verification time unavailable")
	}
	var accepted time.Time
	if release != "" && selectedSessionStep(i).OwnerAcceptance == "required" {
		if !sessionOwnerAccepted(i) {
			return v, fail("missing_coverage", "owner acceptance of the result and candidate required before model release")
		}
		accepted, err = time.Parse(time.RFC3339Nano, latestOwnerGate(i).Effects.CreatedAt)
		if err != nil {
			return v, fail("reconciliation_required", "owner decision time unavailable")
		}
	}
	v.Candidate, v.Release, err = model.CheckPromotion(filepath.Join(s.area, filepath.FromSlash(d.Decision.Inspection.ModelArea)), *work, candidate, release, v.Evidence, verified, accepted)
	if err != nil {
		return v, fail("provider_unavailable", err.Error())
	}
	if release != "" && !validModelDisposition(i, &v) {
		return v, fail("conflict", "released model differs from the accepted candidate")
	}
	return v, nil
}

// InspectSessionModel gives the operator provider inputs, then checks a
// candidate or the complete release. Inspection grants no acceptance.
func (s *Service) InspectSessionModel(q SessionModelRequest) (SessionModelContext, error) {
	var out SessionModelContext
	if q.Schema != SessionSchema || !uuidPattern.MatchString(q.InstanceID) || q.ExpectedRevision == 0 || q.ReleaseRef != "" && q.CandidateRef == "" || len(q.CandidateRef) > 256 || len(q.ReleaseRef) > 256 {
		return out, fail("invalid_request", "exact Session and ordered promotion references required")
	}
	st, head, err := s.load()
	if err != nil {
		return out, err
	}
	i, ok := st.Sessions[q.InstanceID]
	if !ok || i.Revision != q.ExpectedRevision {
		return out, fail("stale_revision", "current Session required")
	}
	d := latestDesign(i)
	if !requiresModelRelease(i) || len(i.Work) < 3 || i.Disposition != nil || i.Advance != nil || i.Rebind != nil || i.Work[2].Evidence == nil || sessionLatestEffects(i).Status != "committed" || (selectedSessionStep(i).Review == "independent" && len(i.Work) != 4) {
		return out, fail("missing_coverage", "current verified and reviewed design implementation required")
	}
	if err = s.sessionCurrent(i); err != nil {
		return out, err
	}
	if err = s.currentDesign(st, i); err != nil {
		return out, err
	}
	if err = s.sessionResultSnapshot(st, i, dispositionResult(i)); err != nil {
		return out, err
	}
	out = SessionModelContext{Schema: SessionSchema, Operation: "session-model-context", InstanceID: i.ID, Revision: i.Revision, ModelArea: d.Decision.Inspection.ModelArea, WorkRef: d.Decision.Inspection.WorkRef, CodeDigest: i.Work[2].Evidence.Request.Candidate.Digest, Checks: workPath(i.Work[2])}
	if q.CandidateRef != "" {
		v, err := s.modelPromotion(i, q.CandidateRef, q.ReleaseRef)
		if err != nil {
			return SessionModelContext{}, err
		}
		out.Candidate = &v.Candidate
		if q.ReleaseRef != "" {
			out.ModelRelease = &v
		}
	}
	_, last, err := s.load()
	if err != nil {
		return SessionModelContext{}, err
	}
	if last != head {
		return SessionModelContext{}, fail("stale_revision", "Session state changed during observation")
	}
	return out, nil
}
func (s *Service) checkModelDisposition(st snapshot, i SessionInstance, release *SessionModelRelease, tx *projecthistory.Transaction) error {
	if err := s.currentDesignIn(st, i, tx); err != nil {
		return err
	}
	if release == nil {
		return nil
	}
	actual, err := s.modelPromotion(i, release.Candidate.Ref, release.Release.Ref)
	if err != nil {
		return err
	}
	if actual != *release {
		return fail("stale_revision", "model release differs from owner selection")
	}
	return nil
}
