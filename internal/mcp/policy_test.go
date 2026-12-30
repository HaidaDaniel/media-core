package mcp

import (
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	"testing"
)

func TestMCPPolicyEffects(t *testing.T) {
	env := openInventoryEnv(t, "", "", false, RuntimeConfig{}, true)
	res, err := env.session.ListTools(env.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := New(env.svc, nil)
	for _, tool := range res.Tools {
		if srv.access(env.ctx, tool.Name, nil).Read != tool.Annotations.ReadOnlyHint {
			t.Errorf("check effect for %s", tool.Name)
		}
	}
}
func TestMCPPolicyIndirect(t *testing.T) {
	e := sparsePlan(t)
	ctx := domain.Command(t.Context(), domain.Web)
	view, err := e.svc.GetEdition(ctx, e.edition)
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.PreviewAccess(ctx, store.PolicyChange{Action: "lock", WorkID: view.WorkID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.svc.ConfirmAccess(ctx, app.AccessConfirmation{Preview: p, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	r := e.call("create_download_job", planArgs{"provider": "narou", "source_id": "n1234a", "missing_chapters": []int{210}, "confirm": true})
	if failureCode(t, r) != "forbidden" || len(e.plan().Jobs) != 0 {
		t.Fatal("indirect source scheduled a job")
	}
}
