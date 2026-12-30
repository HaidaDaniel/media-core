package app

import (
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestPolicyApproval(t *testing.T) {
	s := newTestService(t)
	owner := domain.Command(t.Context(), domain.Web)
	actor := domain.Command(t.Context(), domain.MCPStdio)
	work, _ := seedExportHistory(t, s)
	c, key, err := s.db.ManageClient(owner, "issue", store.ClientProfile{Name: "secret-label", Profile: "editor"})
	if err != nil {
		t.Fatal(err)
	}
	preview := func(in store.PolicyChange) AccessPreview {
		t.Helper()
		p, err := s.PreviewAccess(owner, in)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	confirm := func(p AccessPreview) error {
		_, err := s.ConfirmAccess(owner, AccessConfirmation{Preview: p, Confirm: true})
		return err
	}
	grant := preview(store.PolicyChange{Action: "assign", ClientID: c.ID, Profile: "reader"})
	lock := preview(store.PolicyChange{Action: "lock", WorkID: work})
	changed := lock
	changed.Change = grant.Change
	if confirm(changed) == nil || confirm(lock) != nil || confirm(grant) == nil {
		t.Fatal("tampered or stale policy accepted, or first confirmation failed")
	}
	if _, err := s.PreviewAccess(actor, store.PolicyChange{Action: "unlock", WorkID: work}); err == nil {
		t.Fatal("MCP unlocked a work")
	}
	if err := confirm(preview(grant.Change)); err != nil {
		t.Fatal(err)
	}
	stale := store.WithClient(domain.ClientCommand(owner, c.ID), c)
	if _, err := s.AccessStatus(stale, work); err == nil || appError(t, err).Code != ErrForbidden {
		t.Fatal("stale client")
	}
	fresh, err := s.AuthenticateClient(owner, key)
	if err != nil || fresh.Profile != "reader" {
		t.Fatal("grant did not update")
	}
	v, err := s.AccessStatus(store.WithClient(domain.ClientCommand(owner, c.ID), fresh), work)
	if err != nil || len(v.Clients) > 0 || len(v.Events) > 0 || !v.Locked || v.Paused {
		t.Fatal("redacted client status", v, err)
	}
	_, raw := exportDocument(t, s)
	if strings.Contains(raw, "secret-label") || strings.Contains(raw, key) || len(tableRowsFrom(t, raw, "mcp_denials")) != 1 || len(tableRowsFrom(t, raw, "mcp_policy_events")) != 3 {
		t.Fatal("decision export")
	}
	if err := confirm(preview(store.PolicyChange{Action: "unlock", WorkID: work})); err != nil {
		t.Fatal(err)
	}
}
