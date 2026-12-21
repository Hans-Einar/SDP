package governance

import (
	"path"
	"reflect"
	"slices"

	"github.com/Hans-Einar/SDP/SDPTool/projecthistory"
)

const sessionDesignStateSchema = "sdp-project-governance-state/0.24"

func sessionHostProfile(schema string) bool {
	return schema == sessionHostStateSchema || schema == sessionDesignStateSchema
}

// The caller supplies a selector and a review hash, never the trusted basis.
type SessionDesignDecision struct {
	Schema         string               `json:"schema"`
	ProjectRef     string               `json:"projectRef"`
	CheckoutID     string               `json:"checkoutId"`
	OperationID    string               `json:"operationId"`
	Decision       string               `json:"decision"`
	Reason         string               `json:"reason"`
	Inspection     SessionDesignRequest `json:"inspection"`
	ReviewRevision string               `json:"reviewRevision"`
}

type SessionDesignRecord struct {
	Decision SessionDesignDecision `json:"decision"`
	Basis    SessionDesignBasis    `json:"basis"`
}

func (d SessionDesignDecision) valid() bool {
	return d.Schema == SessionSchema && uuidPattern.MatchString(d.OperationID) && digestPattern.MatchString(d.ReviewRevision) && validLeaderText(d.Reason, 2048) && slices.Contains([]string{"approved", "changes-requested", "rejected"}, d.Decision) && validDesignInspection(d.Inspection) == nil
}

func (s *Service) DecideSessionDesign(c Caller, d SessionDesignDecision) (SessionMutationResult, error) {
	if !c.controller || !c.owner {
		return SessionMutationResult{}, fail("unauthorized", "actual owner required for a design decision")
	}
	if !d.valid() {
		return SessionMutationResult{}, fail("invalid_request", "exact inspection, review revision, owner decision and reason required")
	}
	return s.recordSessionAssessment(c, decisionAssessment(SessionAssessRequest{}, d), &d)
}

// Reuse the bounded assessment effect log. Each owner decision is its own
// attributed entry. A re-review always names the original impact assessment.
func decisionAssessment(q SessionAssessRequest, d SessionDesignDecision) SessionAssessRequest {
	q.Schema, q.ProjectRef, q.CheckoutID = d.Schema, d.ProjectRef, d.CheckoutID
	q.OperationID, q.InstanceID, q.ExpectedRevision = d.OperationID, d.Inspection.InstanceID, d.Inspection.ExpectedRevision
	return q
}
func underlyingAssessment(i SessionInstance) SessionAssessment {
	for n := len(i.Assessments) - 1; n >= 0; n-- {
		if i.Assessments[n].Design == nil {
			return i.Assessments[n]
		}
	}
	return SessionAssessment{}
}
func latestDesign(i SessionInstance) *SessionDesignRecord {
	if len(i.Assessments) == 0 {
		return nil
	}
	return i.Assessments[len(i.Assessments)-1].Design
}
func downgradesDecision(i SessionInstance, q SessionAssessRequest) bool {
	step := selectedSessionStep(i)
	for _, past := range i.Past {
		if past.Transition.Request.Action == "rework" && selectedSessionStep(past.Execution).ID == step.ID && downgradesDecision(past.Execution, q) {
			return true
		}
	}
	for _, a := range i.Assessments {
		if a.Design != nil && (assessmentImpact(a.Request, step) == "changed" && assessmentImpact(q, step) != "changed" || a.Request.Blueprint.Requirement == "required" && q.Blueprint.Requirement != "required") {
			return true
		}
	}
	return false
}

// Historical checks are independent of today's mutable model and Blueprint.
func validDesignRecord(prior SessionInstance, a SessionAssessment) bool {
	d, b := a.Design.Decision, a.Design.Basis
	original := underlyingAssessment(prior)
	step := selectedSessionStep(prior)
	av := assessmentView(original)
	av.DesignImpact = assessmentImpact(original.Request, step)
	return d.valid() && original.Effects.Status == "committed" && b.Request == d.Inspection && original.Request.OperationID == d.Inspection.AssessmentID &&
		reflect.DeepEqual(decisionAssessment(original.Request, d), a.Request) && reflect.DeepEqual(b.Assessment, *av) && b.BindingDigest == prior.Context.BindingDigest && reflect.DeepEqual(b.Scope, step) &&
		(av.DesignImpact == "changed" || av.Blueprint.Requirement == "required") && av.DesignImpact != "unknown" && av.Blueprint.Requirement != "unknown" &&
		b.Work.Source.Artifact != nil && b.Work.Source.Artifact.Kind == "work" && b.Work.Source.Status == "clean" && digestPattern.MatchString(b.TaskDigest) &&
		(av.Blueprint.Requirement != "required" || b.Blueprint != nil) && (b.Blueprint != nil) == (b.Request.BlueprintAssignment != "") &&
		designRevision(d.ProjectRef, d.CheckoutID, b) == d.ReviewRevision
}

func designClaims(st snapshot, i SessionInstance, q SessionDesignRequest) error {
	area := path.Join("SDP", q.ModelArea)
	for _, p := range selectedSessionStep(i).WritablePaths {
		if overlaps(p, area) || overlaps(p, q.TaskPath) || overlaps(p, "SDP/Blueprints") {
			return fail("conflict", "implementation writes overlap design inputs")
		}
	}
	for id, other := range st.Sessions {
		if id == i.ID || other.Disposition != nil && other.Disposition.Effects.Status == "committed" {
			continue
		}
		d := latestDesign(other)
		if d != nil && d.Decision.Decision == "approved" && d.Decision.Inspection.ModelArea == q.ModelArea && d.Decision.Inspection.WorkRef == q.WorkRef {
			return fail("conflict", "another Session holds this WORK")
		}
	}
	return nil
}

func (s *Service) currentDesign(st snapshot, i SessionInstance) error {
	return s.currentDesignIn(st, i, nil)
}
func (s *Service) currentDesignIn(st snapshot, i SessionInstance, tx *projecthistory.Transaction) error {
	record := latestDesign(i)
	if record == nil {
		return nil
	}
	d := record.Decision
	if d.Decision != "approved" {
		return fail("missing_coverage", "owner design decision: "+d.Decision)
	}
	if err := designClaims(st, i, d.Inspection); err != nil {
		return err
	}
	b, err := s.sessionDesignSources(i, d.Inspection, underlyingAssessment(i), tx)
	if err != nil {
		return err
	}
	if designRevision(st.Project, st.CheckoutID, b) != d.ReviewRevision {
		return fail("stale_revision", "reviewed design changed; replan and obtain a new owner decision")
	}
	return nil
}

func validSessionHandoff(i SessionInstance, start SessionWorkRequest) bool {
	a := i.Assessments[len(i.Assessments)-1]
	if a.Effects.Status != "committed" || start.AssessmentID != a.Request.OperationID {
		return false
	}
	if record := a.Design; record != nil {
		return record.Decision.Decision == "approved" && start.DesignRevision == record.Decision.ReviewRevision && start.Outcome == record.Basis.Task.Intent
	}
	return start.DesignRevision == "" && assessmentImpact(a.Request, selectedSessionStep(i)) == "unchanged" && a.Request.Blueprint.Requirement == "not-required"
}

// SessionDesignBrief is the bounded first page supplied in sessionWork. The
// reviewed record and bundle retain full constraints, facts and unknowns.
type SessionDesignBrief struct {
	Task              string   `json:"task"`
	Intent            string   `json:"intent"`
	TaskDigest        string   `json:"taskDigest"`
	WorkHead          string   `json:"workHead"`
	WorkDigest        string   `json:"workDigest"`
	System            string   `json:"system,omitempty"`
	NowRef            string   `json:"nowRef,omitempty"`
	NowHead           string   `json:"nowHead,omitempty"`
	NowDigest         string   `json:"nowDigest,omitempty"`
	BlueprintRevision string   `json:"blueprintRevision,omitempty"`
	BlueprintIndex    string   `json:"blueprintIndex,omitempty"`
	UnknownCount      int      `json:"unknownCount"`
	Context           []string `json:"context"`
	AllowedChanges    []string `json:"allowedChanges"`
	More              bool     `json:"more"`
}

func designBrief(b SessionDesignBasis) *SessionDesignBrief {
	brief := &SessionDesignBrief{Task: b.Task.ID, Intent: b.Task.Intent, TaskDigest: b.TaskDigest, WorkHead: b.Work.Source.Artifact.Head, WorkDigest: b.Work.Source.LiveDigest, Context: []string{}, AllowedChanges: []string{}}
	if bp := b.Blueprint; bp != nil {
		brief.System, brief.NowRef, brief.NowHead, brief.NowDigest = bp.Binding.System, bp.Binding.From, bp.Now.Head, bp.Now.SourceDigest
		brief.BlueprintRevision = bp.Binding.Revision
		brief.BlueprintIndex = path.Join("SDP", bp.Binding.Bundle, "index.md")
		brief.UnknownCount = len(bp.Unknowns)
	}
	add := func(dest *[]string, line string) {
		if len(*dest) >= 12 || len(line) > 256 {
			brief.More = true
			return
		}
		*dest = append(*dest, line)
	}
	for _, key := range b.Task.Context {
		add(&brief.Context, key)
	}
	for _, change := range b.Task.AllowedChanges {
		target := change.Element
		if target == "" {
			target = change.Fact
		}
		add(&brief.AllowedChanges, change.Change+" "+target)
	}
	return brief
}
