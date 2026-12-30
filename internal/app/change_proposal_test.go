package app

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func proposalFixture(t *testing.T) (*Service, context.Context, ProposalRequest, store.Proposal, ProposalDecision) {
	t.Helper()
	s, in := editFixture(t)
	in.Edits[0].Position = "145"
	c, _, err := s.db.ManageClient(t.Context(), "issue", store.ClientProfile{Name: "assistant-fixture", Profile: "assistant"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := store.WithClient(domain.ClientCommand(t.Context(), c.ID), c)
	req := ProposalRequest{RequestID: "private-request", Edits: in.Edits}
	p, err := s.ProposeEdits(ctx, req)
	if err != nil || p.Status != "pending" || p.Proposer != "mcp_client/"+c.ID || len(p.Plan.Members) != 2 || p.Plan.Members[0].Current.Value != "42" || p.Plan.Members[0].Restore.Value != "145" || p.Plan.Members[1].Restore.Value != "8" {
		t.Fatal(err, p)
	}
	assertEdition(t, s, in.Edits[0].EditionID, "42", 0, *in.Edits[0].BaseRevision)
	return s, ctx, req, p, ProposalDecision{Seq: p.Seq, Version: p.Version, Action: "approve", Confirm: true}
}

func TestProposalRace(t *testing.T) {
	s, ctx, req, p, approve := proposalFixture(t)
	if got, err := s.ProposeEdits(ctx, req); err != nil || !reflect.DeepEqual(p, got) {
		t.Fatal("submit retry", got, err)
	}
	req.Edits[0].Position = "146"
	if _, err := s.ProposeEdits(ctx, req); err == nil {
		t.Fatal("changed retry")
	}
	if _, err := s.DecideProposal(ctx, approve); appError(t, err).Code != ErrForbidden {
		t.Fatal(err)
	}
	bad := approve
	bad.Version = "x" + approve.Version[1:]
	if _, err := s.DecideProposal(editCtx(t), bad); err == nil {
		t.Fatal("wrong version")
	}
	db, err := store.Open(filepath.Dir(s.db.Path()))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	type answer struct {
		v   store.Proposal
		err error
	}
	results := make(chan answer, 2)
	start := make(chan struct{})
	for _, svc := range []*Service{s, NewService(db)} {
		go func() {
			<-start
			v, err := svc.DecideProposal(editCtx(t), approve)
			results <- answer{v, err}
		}()
	}
	close(start)
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.v.Status != "applied" || a.v.Reviewer != "shared_owner" || !reflect.DeepEqual(a.v, b.v) || a.v.Receipt == nil {
		t.Fatal(a, b)
	}
	id, rev := req.Edits[0].EditionID, *req.Edits[0].BaseRevision
	assertEdition(t, s, id, "145", 8, rev+2)
	group := a.v.Receipt.GroupID
	list, err := s.ListChanges(ctx, TimelineQuery{GroupID: group})
	if err != nil || len(list.Items) != 2 || list.Items[0].Actor != "shared_owner" {
		t.Fatal(err, list)
	}
	_, raw := exportDocument(t, s)
	rows := tableRowsFrom(t, raw, "change_proposals")
	if len(rows) != 1 || rows[0]["status"] != "applied" || rows[0]["request_hash"] != nil || rows[0]["edits"] != nil {
		t.Fatal("unexpected export")
	}
	_, undo := previewEdit(t, s, store.EditIntent{GroupID: group}, "undo-proposal")
	confirmEdit(t, s, undo)
	assertEdition(t, s, id, "42", 0, rev+4)
	if got, err := s.DecideProposal(editCtx(t), approve); err != nil || !reflect.DeepEqual(a.v, got) {
		t.Fatal(err)
	}
	assertEdition(t, s, id, "42", 0, rev+4)
	t.Log("assistant self-approval forbidden, two DB connections, one receipt and 2 events, 42 → 145/8 → 42, replay after undo unchanged")
}
func TestProposalDecisions(t *testing.T) {
	for _, kind := range []string{"expired", "rejected", "stale", "lock", "pause", "revoked", "failure"} {
		t.Run(kind, func(t *testing.T) {
			s, _, req, p, choice := proposalFixture(t)
			id, rev := req.Edits[0].EditionID, *req.Edits[0].BaseRevision
			status, pos := kind, "42"
			switch kind {
			case "expired":
				s.now = func() time.Time { return time.Unix(p.ExpiresAt, 0) }
				list, err := s.ListProposals(editCtx(t), store.ProposalQuery{Status: "expired"})
				if err != nil || len(list.Items) != 1 || list.Items[0].Status != "expired" {
					t.Fatal(err, list)
				}
			case "rejected":
				choice.Action = "reject"
			case "stale":
				pos = "146"
				mustRecordProgressView(t, s, RecordProgressRequest{MutationBase: mustBase(t, "manual", rev), EditionID: id, Unit: domain.UnitChapter, Position: pos})
				rev++
			case "lock", "pause":
				change := store.PolicyChange{Action: kind}
				if kind == "lock" {
					change.WorkID = p.Plan.Members[0].Target.WorkID
				}
				prev, err := s.PreviewAccess(editCtx(t), change)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := s.ConfirmAccess(editCtx(t), AccessConfirmation{Preview: prev, Confirm: true}); err != nil {
					t.Fatal(err)
				}
				if _, err := s.DecideProposal(editCtx(t), choice); appError(t, err).Code != ErrForbidden {
					t.Fatal("lock bypass")
				}
				status = "pending"
			case "revoked":
				if _, _, err := s.db.ManageClient(t.Context(), "revoke", store.ClientProfile{ID: p.Proposer[len("mcp_client/"):]}); err != nil {
					t.Fatal(err)
				}
				status = "stale"
			case "failure":
				if _, err := s.db.DB().Exec("CREATE TRIGGER fail_decision BEFORE UPDATE ON change_proposals BEGIN SELECT RAISE(ABORT,'injected'); END"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.DecideProposal(editCtx(t), choice); err == nil {
					t.Fatal("partial approval")
				}
				status = "pending"
			}
			if status != "pending" {
				for range 2 {
					v, err := s.DecideProposal(editCtx(t), choice)
					if err != nil || v.Status != status || v.Receipt != nil {
						t.Fatal(v, err)
					}
				}
				if kind == "rejected" {
					choice.Action = "approve"
					if _, err := s.DecideProposal(editCtx(t), choice); err == nil {
						t.Fatal("overwrote rejection")
					}
				}
			}
			list, err := s.ListProposals(editCtx(t), store.ProposalQuery{Status: status})
			if err != nil || len(list.Items) != 1 || list.Items[0].Status != status {
				t.Fatal(list, err)
			}
			assertEdition(t, s, id, pos, 0, rev)
			t.Log(kind, status, pos, "no rating")
		})
	}
}
