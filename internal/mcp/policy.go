package mcp

import (
	"context"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

// Classify the server's typed command. A caller cannot select the effect
// class or claim an unrelated target via its actor or protocol metadata.
func (s *Server) access(ctx context.Context, name string, in any) store.AccessRequest {
	r := store.AccessRequest{Tool: name}
	switch name {
	case "propose_edits", "record_progress", "set_consumption", "retract_progress", "set_intention", "set_tag", "write_note", "record_rating", "set_reading_position", "change_bookmark":
		r.Personal = true
	case "confirm_edits":
		if request, ok := in.(app.ConfirmEditRequest); ok {
			r.Personal = request.Intent.Operation() == "apply_batch"
		}
	case "decide_proposal", "confirm_access", "bind_library_source", "bind_release", "change_watch", "clear_artwork_cache", "confirm_watch", "create_download_job", "create_entry", "create_translation_draft", "discover_book", "import_inbox", "import_releases", "import_translation", "rebind_release", "request_downloads", "revoke_release", "select_artwork", "set_acquisition_policy", "update_catalog", "write_origin", "write_reference", "write_relation":
		// Full profile. A tool that mixes effects takes the stronger requirement.
	case "list_proposals", "get_access", "preview_access", "search_library", "get_work", "get_edition", "get_history", "list_related", "list_activity", "resolve_addition", "list_releases", "list_pending_imports", "get_release_binding", "get_library_status", "get_library_work", "get_library_edition", "get_library_source", "list_library_translations", "get_library_translation_progress", "get_library_job", "get_watch_status", "get_watch_history", "list_watches", "get_book_status", "read_original", "read_translation", "list_artwork_providers", "search_artwork", "get_artwork_preview", "get_artwork_image", "find_missing_artwork", "list_changes", "get_change", "preview_edits", "list_inbox", "preview_inbox", "get_download_plan", "preview_watch", "get_reading_position", "list_bookmarks", "export_book":
		r.Read = true
	}
	r.Resolve = func() store.Targets { return s.writeTargets(ctx, in) }
	return r
}

func valueOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func (s *Server) writeTargets(ctx context.Context, input any) store.Targets {
	t := store.Targets{}
	edition := func(id string) { t.Editions = append(t.Editions, id) }
	work := func(id string) { t.Works = append(t.Works, id) }
	target := func(scope, id string) {
		switch scope {
		case "work":
			work(id)
		case "edition":
			edition(id)
		default:
			t.Unresolved = true
		}
	}
	switch v := input.(type) {
	case recordProgressInput:
		edition(v.EditionID)
	case setConsumptionInput:
		edition(v.EditionID)
	case retractProgressInput:
		edition(v.EditionID)
	case recordRatingInput:
		edition(v.EditionID)
	case setIntentionInput:
		edition(v.EditionID)
	case positionCommand:
		edition(v.EditionID)
	case bookmarkCommand:
		edition(v.EditionID)
	case setTagInput:
		target(v.TargetScope, v.TargetID)
	case writeNoteInput:
		if v.Action == NoteAdd {
			target(valueOrEmpty(v.TargetScope), valueOrEmpty(v.TargetID))
		} else {
			t.Notes = []string{valueOrEmpty(v.NoteID)}
		}
	case writeReferenceInput:
		edition(v.EditionID)
	case writeOriginInput:
		edition(valueOrEmpty(v.EditionID))
		for _, id := range []*string{v.ClaimID, v.ReplacesID} {
			if id != nil {
				t.Claims = append(t.Claims, *id)
			}
		}
	case writeRelationInput:
		if v.Action == RelationConfirm || v.Action == RelationRevoke {
			t.Relations = []string{valueOrEmpty(v.RelationID)}
		} else {
			target(valueOrEmpty(v.Scope), valueOrEmpty(v.FromID))
			target(valueOrEmpty(v.Scope), valueOrEmpty(v.ToID))
			if v.ReplacesID != nil {
				t.Relations = append(t.Relations, *v.ReplacesID)
			}
		}
	case createEntryInput:
		// An identity, duplicate choice or post-create lookup can resolve a
		// different existing work. Only independent title creation is local.
		t.NewOnly = v.WorkID == nil && len(v.References) == 0 && v.Choice == nil && v.CandidateToken == nil && !v.Discover
	case updateCatalogInput:
		if v.WorkID != nil {
			work(*v.WorkID)
		}
		if v.EditionID != nil {
			edition(*v.EditionID)
		}
		if v.Action == ActionAddEdition && len(v.References) > 0 {
			t.Unresolved = true
		}
	case app.ProposalRequest:
		t.Intent = store.EditIntent{Edits: v.Edits}
	case app.ProposalDecision:
		t.Proposal = v.Seq
	case app.ConfirmEditRequest:
		t.Intent = v.Intent
	case coverPick:
		work(v.Work)
		if v.Edition != "" {
			edition(v.Edition)
		}
	case discoveryInput:
		work(v.Work)
	case watchControl:
		edition(v.EditionID)
	case bindBook:
		work(v.WorkID)
		edition(v.EditionID)
	case publishInbox:
		if pinned, ok := s.inbox.get(domain.ChangeFrom(ctx).Actor, v.Choice); ok {
			edition(pinned.request.EditionID)
		}
	case draftInput:
		edition(v.EditionID)
	case translationImport:
		edition(v.EditionID)
	case downloadSelection:
		edition(v.EditionID)
		t.SourceProvider, t.SourceID = "narou", v.SourceID
	case queueJob:
		t.SourceProvider, t.SourceID = v.Provider, v.SourceID
	case policyInput:
		t.SourceProvider, t.SourceID = v.Provider, v.SourceID
	default:
		// Global cache deletion, producer batches, binding changes and new
		// watch adoption have dynamic or library-wide scope.
		t.Unresolved = true
	}
	return t
}
