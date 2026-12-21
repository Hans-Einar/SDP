package governance

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Hans-Einar/SDP/SDPTool/blueprints"
	"github.com/Hans-Einar/SDP/SDPTool/blueprintstate"
)

func inspectDecision(t *testing.T, s *Service, q SessionDesignRequest, decision string) SessionDesignDecision {
	t.Helper()
	c, err := s.InspectSessionDesign(q)
	if err != nil || c.Status != "current" {
		t.Fatal(err, c.Holds)
	}
	st, _, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	return SessionDesignDecision{SessionSchema, s.project, st.CheckoutID, newTestID(), decision, "Synthetic owner decision for exact fixture basis", q, c.ReviewRevision}
}
func applyDecision(t *testing.T, s *Service, d SessionDesignDecision) SessionWorkRequest {
	t.Helper()
	p, err := s.DecideSessionDesign(LocalOwner(), d)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.ResumeSession(LocalController(), SessionResumeRequest{SessionSchema, d.ProjectRef, d.CheckoutID, newTestID(), p.InstanceID, p.Revision, "Publish owner decision"})
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.ReadSession(d.Inspection.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	return withWorkSkills(t, s, SessionWorkRequest{Schema: SessionSchema, ProjectRef: d.ProjectRef, CheckoutID: d.CheckoutID, OperationID: newTestID(), InstanceID: p.InstanceID, ExpectedRevision: r.Revision, AssessmentID: d.OperationID, DesignRevision: d.ReviewRevision, Reason: "Implement reviewed fixture task", Outcome: v.Steps[0].Assessment.Brief.Intent})
}

func TestSessionDesignDecisionAuthorizesExactTask(t *testing.T) {
	s, q := sessionDesignFixture(t)
	for _, value := range []string{"changes-requested", "rejected", "approved"} {
		d := inspectDecision(t, s, q, value)
		if _, err := s.DecideSessionDesign(LocalController(), d); err == nil {
			t.Fatal("controller impersonated owner")
		}
		bad := d
		bad.ReviewRevision = hash([]byte("another design"))
		if _, err := s.DecideSessionDesign(LocalOwner(), bad); err == nil {
			t.Fatal("uninspected revision")
		}
		w := applyDecision(t, s, d)
		if _, err := s.DecideSessionDesign(LocalOwner(), d); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DecideSessionDesign(LocalController(), d); err == nil {
			t.Fatal("controller replayed owner decision")
		}
		if _, err := s.DecideSessionDesign(LocalOwner(), bad); err == nil {
			t.Fatal("changed duplicate")
		}
		v, err := s.ReadSession(q.InstanceID)
		if err != nil || v.Steps[0].Assessment.Decision.Decision != value || slices.Contains(v.NextActions, "session-start") != (value == "approved") {
			t.Fatal(err, v.NextActions)
		}
		q.ExpectedRevision = w.ExpectedRevision
		if value != "approved" {
			if _, err = s.StartSession(LocalController(), w); err == nil {
				t.Fatal("negative decision allowed start")
			}
			continue
		}
		badWork := w
		badWork.Outcome = "Another implementation"
		if _, err = s.StartSession(LocalController(), badWork); err == nil {
			t.Fatal("task substitution")
		}
		start, err := s.StartSession(LocalController(), w)
		if err != nil {
			t.Fatal(err)
		}
		resume := workResume(w, start)
		task := filepath.Join(s.root, q.TaskPath)
		raw := mustFile(t, task)
		if err = os.WriteFile(task, append(raw, ' '), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = s.ResumeSession(LocalController(), resume); err == nil {
			t.Fatal("stale task resumed")
		}
		if err = os.WriteFile(task, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = s.ResumeSession(LocalController(), resume); err != nil {
			t.Fatal(err)
		}
		run, err := s.Read(w.OperationID)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(task, append(raw, ' '), 0600); err != nil {
			t.Fatal(err)
		}
		ctx, err := s.sessionRunContext(run.Run)
		if err != nil || ctx.Coverage != "stale" {
			t.Fatal("continued on stale design", err)
		}
		replan := advanceRequest(t, s, w.InstanceID, "rework", "S1", "design", d.OperationID)
		if _, err = s.AdvanceSession(LocalController(), replan); err == nil {
			t.Fatal("controller retired owner design")
		}
		p, err := s.AdvanceSession(LocalOwner(), replan)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.ResumeSession(LocalController(), workResume(w, p)); err != nil {
			t.Fatal(err)
		}
		st, _, err := s.load()
		if err != nil || st.Runs[w.OperationID].State != "canceled" {
			t.Fatal(err)
		}
		old := st.Sessions[w.InstanceID].Past[0].Execution
		lowered := underlyingAssessment(old).Request
		lowered.Criteria[0].Impact = "unchanged"
		if !downgradesDecision(old, lowered) {
			t.Fatal("design requirement lost across rework")
		}
	}
}
func TestSessionDesignDecisionBlueprint(t *testing.T) {
	s, q := sessionDesignConfigured(t, true)
	d := inspectDecision(t, s, q, "approved")
	w := applyDecision(t, s, d)
	_, run := startWork(t, s, w)
	hold := blueprintstate.Request{Schema: blueprintstate.Schema, ID: q.BlueprintAssignment, Expected: q.BlueprintEvent, EventID: "EVT-BPA-SESSION-DESIGN-2", OccurredAt: "2026-10-18T00:01:00Z", Action: "hold", Reason: "Review changed assignment"}
	if _, err := blueprints.ApplyAssignment(s.area, blueprintstate.Principal{Actor: "fixture-controller", Authority: "controller"}, hold); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Transition(LocalController(), transition(run, "start")); err == nil {
		t.Fatal("superseded Blueprint event allowed dispatch")
	}
}

func TestSessionBlueprintContextDoesNotRequireDesignRelease(t *testing.T) {
	s, q := sessionDesignConfigured(t, true)
	st, _, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	a := underlyingAssessment(st.Sessions[q.InstanceID]).Request
	a.OperationID, a.ExpectedRevision = newTestID(), q.ExpectedRevision
	a.Criteria[0].Impact = "unchanged"
	a.Criteria[0].Rationale = "The task only reads the contract to update documentation."
	done := commitAssessment(t, s, a)
	q.AssessmentID, q.ExpectedRevision = a.OperationID, done.Revision
	w := applyDecision(t, s, inspectDecision(t, s, q, "approved"))
	done, r := startWork(t, s, w)
	v := progressRequest(t, s, w, done, reportWork(t, s, r))
	done = commitResult(t, s, "progress", v)
	v.OperationID, v.ExpectedRevision = newTestID(), done.Revision
	done = commitResult(t, s, "verify", v)
	review := passingSessionReview(t, s, v, done)
	done = commitResult(t, s, "review", review)
	d := SessionDisposeRequest{Schema: SessionSchema, ProjectRef: s.project, CheckoutID: st.CheckoutID, OperationID: newTestID(), InstanceID: q.InstanceID, ExpectedRevision: done.Revision, ExpectedRunRevision: review.ExpectedRunRevision, ResultID: review.OperationID, System: "SDPTOOL", Reason: "Document unchanged design using required context", Cards: []SessionCardDisposition{{"KB-SDP-001", "contribution-completed", "Documented selected contribution", "Other contributions remain"}, {"KB-SDP-002", "completed", "Documented existing contract", ""}}}
	completeFixtureDisposition(t, s, d)
	assertDisposed(t, s, d)
}
