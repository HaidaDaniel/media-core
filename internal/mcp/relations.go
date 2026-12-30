package mcp

import (
	"context"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Relation and origin tool names.
const (
	ToolListRelated   = "list_related"
	ToolWriteRelation = "write_relation"
	ToolWriteOrigin   = "write_origin"
)

// write_relation / write_origin actions.
const (
	RelationPropose         = "propose"
	RelationCreateConfirmed = "create_confirmed"
	RelationConfirm         = "confirm"
	RelationRevoke          = "revoke"
)

func relationScopeSchema() map[string]any {
	return map[string]any{
		"type": "string",
		"enum": []any{string(domain.ScopeWork), string(domain.ScopeEdition)},
	}
}

func relationTypeSchema() map[string]any {
	return map[string]any{
		"type": "string",
		"enum": []any{
			string(domain.RelationAdaptationOf), string(domain.RelationTranslationOf),
			string(domain.RelationAlternativeVersion), string(domain.RelationSameUnderlyingWork),
			string(domain.RelationSequelOf), string(domain.RelationSideStoryOf),
			string(domain.RelationRelated),
		},
	}
}

func originKindSchema() map[string]any {
	return map[string]any{
		"type": "string",
		"enum": []any{
			string(domain.OriginOriginal), string(domain.OriginAnimeOriginal),
			string(domain.OriginUnknown),
		},
	}
}

var listRelatedSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"scope", "entity_id"},
	"properties": map[string]any{
		"scope":     relationScopeSchema(),
		"entity_id": map[string]any{"type": "string", "minLength": 1},
		"depth":     map[string]any{"type": "integer", "minimum": 0, "maximum": 3},
	},
}

var writeRelationSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"request_id", "actor", "action"},
	"properties": map[string]any{
		"request_id":        map[string]any{"type": "string", "minLength": 1},
		"actor":             actorSchema(),
		"action":            map[string]any{"type": "string", "enum": []any{RelationPropose, RelationConfirm, RelationRevoke, RelationCreateConfirmed}},
		"scope":             map[string]any{"type": []any{"null", "string"}, "enum": []any{nil, string(domain.ScopeWork), string(domain.ScopeEdition)}},
		"type":              map[string]any{"type": []any{"null", "string"}, "enum": []any{nil, string(domain.RelationAdaptationOf), string(domain.RelationTranslationOf), string(domain.RelationAlternativeVersion), string(domain.RelationSameUnderlyingWork), string(domain.RelationSequelOf), string(domain.RelationSideStoryOf), string(domain.RelationRelated)}},
		"from_id":           map[string]any{"type": []any{"null", "string"}},
		"to_id":             map[string]any{"type": []any{"null", "string"}},
		"provenance":        map[string]any{"type": []any{"null", "string"}},
		"confidence":        map[string]any{"type": []any{"null", "number"}, "minimum": 0, "maximum": 1},
		"replaces_id":       map[string]any{"type": []any{"null", "string"}},
		"relation_id":       map[string]any{"type": []any{"null", "string"}},
		"confirmation":      map[string]any{"type": "boolean"},
		"user_instruction":  map[string]any{"type": []any{"null", "string"}},
		"expected_revision": map[string]any{"type": "integer"},
	},
}

var writeOriginSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"request_id", "actor", "action"},
	"properties": map[string]any{
		"request_id":        map[string]any{"type": "string", "minLength": 1},
		"actor":             actorSchema(),
		"action":            map[string]any{"type": "string", "enum": []any{RelationPropose, RelationConfirm, RelationRevoke, RelationCreateConfirmed}},
		"edition_id":        map[string]any{"type": []any{"null", "string"}},
		"kind":              map[string]any{"type": []any{"null", "string"}, "enum": []any{nil, string(domain.OriginOriginal), string(domain.OriginAnimeOriginal), string(domain.OriginUnknown)}},
		"provenance":        map[string]any{"type": []any{"null", "string"}},
		"replaces_id":       map[string]any{"type": []any{"null", "string"}},
		"claim_id":          map[string]any{"type": []any{"null", "string"}},
		"confirmation":      map[string]any{"type": "boolean"},
		"user_instruction":  map[string]any{"type": []any{"null", "string"}},
		"expected_revision": map[string]any{"type": "integer"},
	},
}

type listRelatedInput struct {
	Scope    string `json:"scope"`
	EntityID string `json:"entity_id"`
	Depth    int    `json:"depth"`
}

type writeRelationInput struct {
	RequestID        string     `json:"request_id"`
	Actor            actorInput `json:"actor"`
	Action           string     `json:"action"`
	Scope            *string    `json:"scope"`
	Type             *string    `json:"type"`
	FromID           *string    `json:"from_id"`
	ToID             *string    `json:"to_id"`
	Provenance       *string    `json:"provenance"`
	Confidence       *float64   `json:"confidence"`
	ReplacesID       *string    `json:"replaces_id"`
	RelationID       *string    `json:"relation_id"`
	Confirmation     bool       `json:"confirmation"`
	UserInstruction  *string    `json:"user_instruction"`
	ExpectedRevision *int64     `json:"expected_revision"`
}

type writeOriginInput struct {
	RequestID        string     `json:"request_id"`
	Actor            actorInput `json:"actor"`
	Action           string     `json:"action"`
	EditionID        *string    `json:"edition_id"`
	Kind             *string    `json:"kind"`
	Provenance       *string    `json:"provenance"`
	ReplacesID       *string    `json:"replaces_id"`
	ClaimID          *string    `json:"claim_id"`
	Confirmation     bool       `json:"confirmation"`
	UserInstruction  *string    `json:"user_instruction"`
	ExpectedRevision *int64     `json:"expected_revision"`
}

func init() {
	trackTools(ToolListRelated, ToolWriteRelation, ToolWriteOrigin)
}

// RegisterRelationTools installs the relation and origin tools. Proposals
// are the default for agent-found edges: a propose creates a proposed
// claim with source provenance, and a confidence number is never
// confirmation. A confirm is an explicit user decision guarded by the
// confirmation flag and the user-instruction context; the cycle guard and
// every domain rule stay in the shared service.
func RegisterRelationTools(s *Server) {
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolListRelated,
		Description: "Traverse confirmed relations from a work or edition. Depth 0 defaults to 1, maximum 3. Proposed edges appear separately.",
		InputSchema: listRelatedSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleListRelated)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolWriteRelation,
		Description: "Use current expected_revision or refresh. propose or create_confirmed needs scope, type, from_id, to_id and provenance. confirm or revoke needs relation_id. Both confirm and create_confirmed require confirmation=true and user_instruction.",
		InputSchema: writeRelationSchema,
		Annotations: writeAnnotations(),
	}, s.handleWriteRelation)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolWriteOrigin,
		Description: "Use edition_id and current expected_revision or refresh. propose or create_confirmed needs kind and provenance. confirm or revoke needs claim_id. Both confirm and create_confirmed require confirmation=true and user_instruction.",
		InputSchema: writeOriginSchema,
		Annotations: writeAnnotations(),
	}, s.handleWriteOrigin)
}

// handleListRelated is the list_related tool.
func (s *Server) handleListRelated(ctx context.Context, _ *mcpsdk.CallToolRequest, in listRelatedInput) (*mcpsdk.CallToolResult, app.RelatedView, error) {
	res, err := s.Service().Related(ctx, domain.RelationScope(in.Scope), in.EntityID, in.Depth)
	if err != nil {
		return Failure(err), app.RelatedView{}, nil
	}
	return nil, res, nil
}

// confirmationGuard checks the explicit intent guard for a confirm
// action: the caller must set confirmation true and supply the
// user-instruction context. A confidence number never satisfies it.
func confirmationGuard(confirmed bool, instruction *string) error {
	if !confirmed {
		return app.NewAppError(app.ErrInvalidArgument, "confirm requires an explicit confirmation true")
	}
	if instruction == nil || strings.TrimSpace(*instruction) == "" {
		return app.NewAppError(app.ErrInvalidArgument, "confirm requires the user_instruction context")
	}
	return nil
}

// handleWriteRelation is the write_relation tool. The action-to-fields
// shape and the confirmation guard are transport concerns; the cycle
// guard, the journal and the revision guard are the shared service's.
func (s *Server) handleWriteRelation(ctx context.Context, _ *mcpsdk.CallToolRequest, in writeRelationInput) (*mcpsdk.CallToolResult, app.RelationView, error) {
	base := app.MutationBase{
		RequestID:        in.RequestID,
		Actor:            in.Actor.toApp(),
		ExpectedRevision: in.ExpectedRevision,
	}
	invalid := func(message string) (*mcpsdk.CallToolResult, app.RelationView, error) {
		return Failure(app.NewAppError(app.ErrInvalidArgument, message)), app.RelationView{}, nil
	}
	switch in.Action {
	case RelationPropose, RelationCreateConfirmed:
		if in.Scope == nil || in.Type == nil || in.FromID == nil || in.ToID == nil || in.Provenance == nil {
			return invalid(in.Action + " requires scope, type, from_id, to_id and provenance")
		}
		state := domain.ClaimProposed
		if in.Action == RelationCreateConfirmed {
			if err := confirmationGuard(in.Confirmation, in.UserInstruction); err != nil {
				return Failure(err), app.RelationView{}, nil
			}
			if in.RelationID != nil {
				return invalid("use confirm to approve an existing proposal")
			}
			state = domain.ClaimConfirmed
		}
		req := app.AddRelationRequest{
			MutationBase: base,
			Scope:        domain.RelationScope(*in.Scope),
			Type:         domain.RelationType(*in.Type),
			FromID:       *in.FromID,
			ToID:         *in.ToID,
			State:        state,
			Provenance:   *in.Provenance,
			Confidence:   in.Confidence,
			ReplacesID:   in.ReplacesID,
		}
		res, err := s.Service().AddRelation(ctx, req)
		if err != nil {
			return Failure(err), app.RelationView{}, nil
		}
		return nil, res, nil
	case RelationConfirm:
		if in.RelationID == nil {
			return invalid("confirm requires relation_id")
		}
		if err := confirmationGuard(in.Confirmation, in.UserInstruction); err != nil {
			return Failure(err), app.RelationView{}, nil
		}
		req := app.ConfirmRelationRequest{
			MutationBase: base,
			RelationID:   *in.RelationID,
		}
		res, err := s.Service().ConfirmRelation(ctx, req)
		if err != nil {
			return Failure(err), app.RelationView{}, nil
		}
		return nil, res, nil
	case RelationRevoke:
		if in.RelationID == nil {
			return invalid("revoke requires relation_id")
		}
		req := app.RevokeRelationRequest{
			MutationBase: base,
			RelationID:   *in.RelationID,
		}
		res, err := s.Service().RevokeRelation(ctx, req)
		if err != nil {
			return Failure(err), app.RelationView{}, nil
		}
		return nil, res, nil
	default:
		return invalid("unknown action " + in.Action)
	}
}

// handleWriteOrigin is the write_origin tool. The action-to-fields shape
// and the confirmation guard are transport concerns; the journal and the
// revision guard are the shared service's.
func (s *Server) handleWriteOrigin(ctx context.Context, _ *mcpsdk.CallToolRequest, in writeOriginInput) (*mcpsdk.CallToolResult, app.OriginView, error) {
	base := app.MutationBase{
		RequestID:        in.RequestID,
		Actor:            in.Actor.toApp(),
		ExpectedRevision: in.ExpectedRevision,
	}
	invalid := func(message string) (*mcpsdk.CallToolResult, app.OriginView, error) {
		return Failure(app.NewAppError(app.ErrInvalidArgument, message)), app.OriginView{}, nil
	}
	switch in.Action {
	case RelationPropose, RelationCreateConfirmed:
		if in.EditionID == nil || in.Kind == nil || in.Provenance == nil {
			return invalid(in.Action + " requires edition_id, kind and provenance")
		}
		state := domain.ClaimProposed
		if in.Action == RelationCreateConfirmed {
			if err := confirmationGuard(in.Confirmation, in.UserInstruction); err != nil {
				return Failure(err), app.OriginView{}, nil
			}
			if in.ClaimID != nil {
				return invalid("use confirm to approve an existing proposal")
			}
			state = domain.ClaimConfirmed
		}
		req := app.RecordOriginRequest{
			MutationBase: base,
			EditionID:    *in.EditionID,
			Kind:         domain.OriginKind(*in.Kind),
			State:        state,
			Provenance:   *in.Provenance,
			ReplacesID:   in.ReplacesID,
		}
		res, err := s.Service().RecordOrigin(ctx, req)
		if err != nil {
			return Failure(err), app.OriginView{}, nil
		}
		return nil, res, nil
	case RelationConfirm:
		if in.EditionID == nil || in.ClaimID == nil {
			return invalid("confirm requires edition_id and claim_id")
		}
		if err := confirmationGuard(in.Confirmation, in.UserInstruction); err != nil {
			return Failure(err), app.OriginView{}, nil
		}
		req := app.ConfirmOriginRequest{
			MutationBase: base,
			EditionID:    *in.EditionID,
			ClaimID:      *in.ClaimID,
		}
		res, err := s.Service().ConfirmOrigin(ctx, req)
		if err != nil {
			return Failure(err), app.OriginView{}, nil
		}
		return nil, res, nil
	case RelationRevoke:
		if in.EditionID == nil || in.ClaimID == nil {
			return invalid("revoke requires edition_id and claim_id")
		}
		req := app.RevokeOriginRequest{
			MutationBase: base,
			EditionID:    *in.EditionID,
			ClaimID:      *in.ClaimID,
		}
		res, err := s.Service().RevokeOrigin(ctx, req)
		if err != nil {
			return Failure(err), app.OriginView{}, nil
		}
		return nil, res, nil
	default:
		return invalid("unknown action " + in.Action)
	}
}
