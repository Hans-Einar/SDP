package governance

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Hans-Einar/SDP/SDPTool/model"
)

func combinedDesignFixture(t *testing.T, area string) {
	t.Helper()
	seed := "language design-core version 0.6.\nunit Boundary.\nsystem Example.\nunit Reader.\nunit Storage.\nunit Writer.\nExample contains Boundary.\nExample contains Reader.\nExample contains Storage.\nExample contains Writer.\n"
	work := func(name, text string) {
		w, err := model.CreateWork(area, name, "", name == "Seed")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(w.Path, "System.design"), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = model.Commit(area, "work:"+name, "Retain "+name, false); err != nil {
			t.Fatal(err)
		}
	}
	work("Seed", seed)
	if _, err := model.Freeze(area, "candidate", "Initial", "work:Seed", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Freeze(area, "release", "0.1.0", "candidate:Initial", "model-only"); err != nil {
		t.Fatal(err)
	}
	work("ReadSide", strings.ReplaceAll(seed, "Reader", "QueryReader"))
	work("WriteSide", strings.ReplaceAll(seed, "Writer", "WriteCommand"))
	if _, err := model.Merge(area, "work:ReadSide", "work:WriteSide", "Target"); err != nil {
		t.Fatal(err)
	}
	v, err := model.Validate(area, "work:Target")
	if err != nil {
		t.Fatal(err)
	}
	a := v.Source.Artifact
	if v.Source.Status != "clean" || len(a.Ledger[len(a.Ledger)-1].Parents) != 2 {
		t.Fatal("combined model lacks committed merge")
	}
}

func designProgress(t *testing.T, s *Service, q SessionDesignRequest, repair bool) SessionWorkRequest {
	t.Helper()
	w := applyDecision(t, s, inspectDecision(t, s, q, "approved"))
	done, r := startWork(t, s, w)
	v, err := s.RunSession(r.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	brief := v.Steps[0].Assessment.Brief
	if brief == nil || brief.NowRef != "release:0.1.0" || brief.NowHead == brief.WorkHead || len(brief.AllowedChanges) != 8 || brief.More || len(mustFile(t, filepath.Join(s.root, brief.BlueprintIndex))) == 0 {
		t.Fatal("incomplete design launch context")
	}
	body := ""
	if repair {
		body = "s.value = v"
	}
	evidenceFile(t, s, "store.go", "package store\ntype Store struct { value string }\nfunc (s *Store) QueryReader() string { return s.value }\nfunc (s *Store) WriteCommand(v string) { "+body+" }\n")
	r = reportWork(t, s, r)
	candidate, err := s.CaptureCandidate(r.Run.ID, []string{"store_test.go"})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "test", "-count=1", "store.go", "store_test.go")
	cmd.Dir = s.root
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	log, testErr := cmd.CombinedOutput()
	if repair && testErr != nil || !repair && (testErr == nil || !strings.Contains(string(log), "read after write failed")) {
		t.Fatalf("unexpected Go test outcome: %v %s", testErr, log)
	}
	verdict := "passed"
	if testErr != nil {
		verdict = "failed"
	}
	artifact := "evidence/store-" + verdict + ".log"
	evidenceFile(t, s, artifact, string(log))
	ev := EvidenceRequest{Schema: EvidenceSchema, ProjectRef: r.ProjectRef, CheckoutID: r.CheckoutID, OperationID: newTestID(), RunID: r.Run.ID, ExpectedRevision: r.Run.Revision, InputRevision: r.Run.InputRevision, ReportID: r.OperationID, Candidate: candidate, Kind: "test", Verdict: verdict, Issuer: "fixture Go test runner", Note: "go test -count=1 store.go store_test.go", Artifact: Source{artifact, hash(log)}}
	if _, err = s.AttachEvidence(LocalController(), ev); err != nil {
		t.Fatal(err)
	}
	pq := SessionWorkRequest{Schema: SessionSchema, ProjectRef: w.ProjectRef, CheckoutID: w.CheckoutID, OperationID: newTestID(), InstanceID: w.InstanceID, ExpectedRevision: done.Revision, Reason: "Record store test result", EvidenceID: ev.OperationID, ExpectedRunRevision: r.Run.Revision}
	done = commitResult(t, s, "progress", pq)
	pq.OperationID = newTestID()
	pq.ExpectedRevision = done.Revision
	return pq
}

// All host, reviewer and owner observations below are synthetic. The provider
// writes real ModelGovernance history under an isolated project.
func TestSessionModelJourney(t *testing.T) {
	root, state := os.Getenv("PG_DESIGN_LAB_ROOT"), os.Getenv("PG_DESIGN_LAB_STATE")
	if (root == "") != (state == "") {
		t.Fatal("explicit isolated lab root and state required together")
	}
	s, q := sessionDesignAt(t, true, root, state, true)
	first := designProgress(t, s, q, false)
	st, _, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.VerifySession(LocalController(), first); err == nil {
		t.Fatal("failed candidate verified")
	}
	done := commitAdvance(t, s, advanceRequest(t, s, q.InstanceID, "rework", "S1", "test", first.EvidenceID))
	sq := SessionSelectRequest{SessionSchema, s.project, st.CheckoutID, newTestID(), q.InstanceID, done.Revision, "S1", "Rework the failed contract"}
	p, err := s.SelectSession(LocalController(), sq)
	if err != nil {
		t.Fatal(err)
	}
	done, err = s.ResumeSession(LocalController(), selectionResume(sq, p))
	if err != nil {
		t.Fatal(err)
	}
	a := underlyingAssessment(st.Sessions[q.InstanceID]).Request
	a.OperationID = newTestID()
	a.ExpectedRevision = done.Revision
	done = commitAssessment(t, s, a)
	q.ExpectedRevision, q.AssessmentID = done.Revision, a.OperationID
	verify := designProgress(t, s, q, true)
	done = commitResult(t, s, "verify", verify)
	review := passingSessionReview(t, s, verify, done)
	done = commitResult(t, s, "review", review)
	mq := SessionModelRequest{Schema: SessionSchema, InstanceID: q.InstanceID, ExpectedRevision: done.Revision}
	info, err := s.InspectSessionModel(mq)
	if err != nil {
		t.Fatal(err)
	}
	area := filepath.Join(s.area, info.ModelArea)
	if _, err = model.Freeze(area, "candidate", "Checked", info.WorkRef, ""); err != nil {
		t.Fatal(err)
	}
	mq.CandidateRef = "candidate:Checked"
	info, err = s.InspectSessionModel(mq)
	if err != nil || info.ModelRelease != nil {
		t.Fatal(err)
	}
	g := SessionOwnerRequest{Schema: SessionSchema, ProjectRef: s.project, CheckoutID: st.CheckoutID, OperationID: newTestID(), InstanceID: q.InstanceID, ExpectedRevision: done.Revision, ExpectedRunRevision: review.ExpectedRunRevision, Action: "request", ResultID: review.OperationID, Reason: "Review the synthetic implementation result"}
	g.GateID = g.OperationID
	if _, err = s.OwnerSession(LocalController(), g); err == nil {
		t.Fatal("owner review without exact model candidate")
	}
	g.ModelCandidate = info.Candidate
	done = commitOwner(t, s, LocalController(), g)
	bad := ownerDecision(g, done.Revision, "accept")
	replacement := *info.Candidate
	replacement.MetadataDigest = hash([]byte("wrong candidate"))
	bad.ModelCandidate = &replacement
	if _, err = s.OwnerSession(LocalOwner(), bad); err == nil {
		t.Fatal("owner gate accepted another candidate")
	}
	done = commitOwner(t, s, LocalOwner(), ownerDecision(g, done.Revision, "accept"))
	d := SessionDisposeRequest{Schema: SessionSchema, ProjectRef: s.project, CheckoutID: st.CheckoutID, OperationID: newTestID(), InstanceID: q.InstanceID, ExpectedRevision: done.Revision, ExpectedRunRevision: g.ExpectedRunRevision, ResultID: review.OperationID, System: "SDPTOOL", Reason: "Synthetic acceptance of verified fixture release", Cards: []SessionCardDisposition{{"KB-SDP-001", "contribution-completed", "Implemented selected contribution", "Other contributions remain"}, {"KB-SDP-002", "completed", "Implemented selected contract", ""}}}
	if _, err = s.DisposeSession(LocalOwner(), d); err == nil {
		t.Fatal("unreleased WORK closed")
	}
	mq.ExpectedRevision = done.Revision
	mq.ReleaseRef = "release:0.1.0"
	if _, err = s.InspectSessionModel(mq); err == nil {
		t.Fatal("unrelated model-only release")
	}
	_, err = model.Freeze(area, "release", "0.2.0", mq.CandidateRef, "verified:"+info.CodeDigest+":"+info.Checks)
	if err != nil {
		t.Fatal(err)
	}
	mq.ReleaseRef = "release:0.2.0"
	info, err = s.InspectSessionModel(mq)
	if err != nil {
		t.Fatal(err)
	}
	d.ModelRelease = info.ModelRelease
	if _, err = s.DisposeSession(LocalController(), d); err == nil {
		t.Fatal("controller impersonated owner")
	}
	wrong := *d.ModelRelease
	wrong.Candidate.MetadataDigest = hash([]byte("substituted candidate"))
	d.ModelRelease = &wrong
	if _, err = s.DisposeSession(LocalOwner(), d); err == nil {
		t.Fatal("substituted candidate")
	}
	d.ModelRelease = info.ModelRelease
	p, err = s.DisposeSession(LocalOwner(), d)
	if err != nil {
		t.Fatal(err)
	}
	resume := disposeResume(d, p)
	crash := errors.New("simulated interruption")
	s.fault = func(point string) error {
		if point == "session-disposition-after-file:1" {
			return crash
		}
		return nil
	}
	if _, err = s.ResumeSession(LocalController(), resume); !errors.Is(err, crash) {
		t.Fatal("missed crash", err)
	}
	s.fault = nil
	if _, err = s.ResumeSession(LocalController(), resume); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ResumeSession(LocalController(), resume); err != nil {
		t.Fatal(err)
	}
	assertDisposed(t, s, d)
	t.Log("synthetic Session", d.InstanceID, "design", info.ModelRelease.DesignRevision, "model", info.ModelRelease.Release.Head, "evidence", info.Checks)
}
