// Contract test for the web/MCP operation inventory. It parses the actual
// httpapi route registrations, compares them with the checked-in fixture, checks
// the live initial MCP tool surface and action enums through a real in-memory
// protocol client, and proves that fixture mutations (dropped mappings,
// unowned pending rows) produce diagnostics naming the offending operation.
package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/mcp"
	"github.com/HaidaDaniel/media-core/internal/store"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const inventoryFixturePath = "tests/contracts/fixtures/web_mcp_inventory.json"

var (
	inventoryIDPattern      = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z0-9_]+)+$`)
	inventoryExcludePattern = regexp.MustCompile(`^exclude\.[A-Za-z0-9_.-]+$`)
	inventoryTaskPattern    = regexp.MustCompile(`^[0-9]{4}$`)
)

type inventoryFixture struct {
	SchemaVersion  string                   `json:"schema_version"`
	MCPSurface     inventoryMCPSurface      `json:"mcp_surface"`
	Operations     []inventoryOperation     `json:"operations"`
	Exclusions     []inventoryExclusion     `json:"exclusions"`
	ToolActionGaps []inventoryToolActionGap `json:"tool_action_gaps"`
	ComposedTools  []inventoryComposedTool  `json:"composed_tools"`
	PendingScopes  []inventoryPendingScope  `json:"pending_scopes"`
	ComposedFlows  []inventoryComposedFlow  `json:"composed_flows"`
	EdgeEvidence   []inventoryEdgeEvidence  `json:"edge_evidence"`
}

type inventoryMCPSurface struct {
	ReadTools  []string            `json:"read_tools"`
	WriteTools []string            `json:"write_tools"`
	Actions    map[string][]string `json:"actions"`
}

type inventoryOperation struct {
	ID           string  `json:"id"`
	Area         string  `json:"area"`
	Operation    string  `json:"operation"`
	UIEntry      string  `json:"ui_entry"`
	Method       string  `json:"method"`
	Route        string  `json:"route"`
	UseCase      string  `json:"use_case"`
	MCPTool      *string `json:"mcp_tool"`
	MCPAction    *string `json:"mcp_action"`
	PendingTask  *string `json:"pending_task"`
	SideEffect   string  `json:"side_effect"`
	Confirmation string  `json:"confirmation"`
	Validation   string  `json:"validation"`
	Failure      string  `json:"failure"`
	Fixture      string  `json:"fixture"`
	OwnerTask    string  `json:"owner_task"`
	SuccessTest  string  `json:"success_test"`
	ErrorTest    string  `json:"error_test"`
	Notes        string  `json:"notes"`
}

type inventoryExclusion struct {
	ID        string `json:"id"`
	Category  string `json:"category"`
	Method    string `json:"method"`
	Route     string `json:"route"`
	Reason    string `json:"reason"`
	OwnerTask string `json:"owner_task"`
}

type inventoryToolActionGap struct {
	ID           string  `json:"id"`
	Tool         string  `json:"tool"`
	Action       *string `json:"action"`
	Kind         string  `json:"kind"`
	UseCase      string  `json:"use_case"`
	VerifiedTask string  `json:"verified_task"`
	OwnerTask    string  `json:"owner_task"`
	Description  string  `json:"description"`
	Fixture      string  `json:"fixture"`
	SuccessTest  string  `json:"success_test"`
	ErrorTest    string  `json:"error_test"`
}

type inventoryComposedTool struct {
	Tool        string                           `json:"tool"`
	Kind        string                           `json:"kind"`
	OwnerTask   string                           `json:"owner_task"`
	Summary     string                           `json:"summary"`
	Components  []inventoryComposedToolComponent `json:"components"`
	SuccessTest string                           `json:"success_test"`
	ErrorTest   string                           `json:"error_test"`
}

type inventoryComposedToolComponent struct {
	OperationID string `json:"operation_id"`
	Role        string `json:"role"`
}

type inventoryPendingScope struct {
	Task      string `json:"task"`
	Title     string `json:"title"`
	Surface   string `json:"surface"`
	OwnerNote string `json:"owner_note"`
}

type inventoryComposedFlow struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	UIEntry      string   `json:"ui_entry"`
	Steps        []string `json:"steps"`
	Promise      string   `json:"promise"`
	PendingTasks []string `json:"pending_tasks"`
	SuccessTest  string   `json:"success_test"`
	ErrorTest    string   `json:"error_test"`
	OwnerTask    string   `json:"owner_task"`
}

type inventoryEdgeEvidence struct {
	ID           string   `json:"id"`
	Claim        string   `json:"claim"`
	Evidence     string   `json:"evidence"`
	OperationIDs []string `json:"operation_ids"`
	SuccessTest  string   `json:"success_test"`
	ErrorTest    string   `json:"error_test"`
	OwnerTask    string   `json:"owner_task"`
}

type inventoryRouteKey struct {
	Method string
	Route  string
}

func (k inventoryRouteKey) String() string { return k.Method + " " + k.Route }

func inventoryLoadFixture(t *testing.T) *inventoryFixture {
	t.Helper()
	raw, err := os.ReadFile("fixtures/web_mcp_inventory.json")
	if err != nil {
		t.Fatalf("read %s: %v", inventoryFixturePath, err)
	}
	var fixture inventoryFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatalf("decode %s: %v", inventoryFixturePath, err)
	}
	return &fixture
}

func inventoryCloneFixture(t *testing.T, fixture *inventoryFixture) *inventoryFixture {
	t.Helper()
	raw, err := json.Marshal(fixture)
	if err != nil {
		t.Fatalf("marshal fixture clone: %v", err)
	}
	var clone inventoryFixture
	if err := json.Unmarshal(raw, &clone); err != nil {
		t.Fatalf("unmarshal fixture clone: %v", err)
	}
	return &clone
}

func inventoryStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func inventoryHas(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func inventorySortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func inventorySet(values []string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, v := range values {
		out[v] = true
	}
	return out
}

// inventoryExpandPattern turns one mux.Handle pattern literal into route keys.
// Explicit "METHOD /path" patterns need no expansion. Methodless patterns are
// only the known read/session registrations; a new unknown methodless pattern
// fails loudly instead of being silently guessed.
func inventoryExpandPattern(pattern string) ([]inventoryRouteKey, error) {
	if strings.HasPrefix(pattern, "/") {
		switch pattern {
		case "/":
			return nil, nil // static asset fallback, not a product operation
		case "/api/v1/works", "/api/v1/works/{id}", "/api/v1/editions/{id}":
			return []inventoryRouteKey{{Method: "GET", Route: pattern}}, nil
		case "/api/v1/session":
			return []inventoryRouteKey{
				{Method: "GET", Route: pattern},
				{Method: "POST", Route: pattern},
				{Method: "DELETE", Route: pattern},
			}, nil
		default:
			return nil, fmt.Errorf("unhandled methodless route registration %q: extend the known methodless expansion map", pattern)
		}
	}
	method, route, ok := strings.Cut(pattern, " ")
	if !ok || method == "" || route == "" {
		return nil, fmt.Errorf("route pattern %q has no method separator", pattern)
	}
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE":
	default:
		return nil, fmt.Errorf("route pattern %q uses unsupported method %q", pattern, method)
	}
	return []inventoryRouteKey{{Method: method, Route: route}}, nil
}

// inventoryRegisteredRoutes uses Go syntax inspection to enumerate every
// Handle or HandleFunc registration in production httpapi files, including
// conditional artwork routes (their config gate is orthogonal to inventory
// coverage). Methodless registrations expand to their known methods.
func inventoryRegisteredRoutes() (map[inventoryRouteKey]string, []string, error) {
	dir := filepath.Join("..", "..", "internal", "httpapi")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	var files []string
	for _, entry := range entries {
		if name := entry.Name(); !entry.IsDir() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			files = append(files, name)
		}
	}
	routes := map[inventoryRouteKey]string{}
	var ignored []string
	for _, name := range files {
		path := filepath.Join(dir, name)
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, nil, fmt.Errorf("parse %s: %w", path, err)
		}
		var parseErr error
		ast.Inspect(parsed, func(node ast.Node) bool {
			if parseErr != nil {
				return false
			}
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Handle" && sel.Sel.Name != "HandleFunc" {
				return true
			}
			if len(call.Args) == 0 {
				parseErr = fmt.Errorf("%s: mux.Handle call has no pattern argument", name)
				return false
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				parseErr = fmt.Errorf("%s: mux.Handle pattern is not a string literal", name)
				return false
			}
			pattern, err := strconv.Unquote(lit.Value)
			if err != nil {
				parseErr = fmt.Errorf("%s: invalid route string literal %s: %w", name, lit.Value, err)
				return false
			}
			keys, err := inventoryExpandPattern(pattern)
			if err != nil {
				parseErr = fmt.Errorf("%s: %w", name, err)
				return false
			}
			if pattern == "/" {
				ignored = append(ignored, pattern)
			}
			for _, key := range keys {
				if previous, exists := routes[key]; exists {
					parseErr = fmt.Errorf("%s: duplicate registered route %s (already in %s)", name, key.String(), previous)
					return false
				}
				routes[key] = name
			}
			return true
		})
		if parseErr != nil {
			return nil, nil, parseErr
		}
	}
	if len(routes) == 0 {
		return nil, nil, fmt.Errorf("no route registrations found in %s", strings.Join(files, ", "))
	}
	return routes, ignored, nil
}

func inventoryValidateFixture(fixture *inventoryFixture) error {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}
	if fixture.SchemaVersion != "1.0" {
		add("schema_version = %q, want 1.0", fixture.SchemaVersion)
	}

	pendingTasks := map[string]bool{}
	for _, scope := range fixture.PendingScopes {
		if !inventoryTaskPattern.MatchString(scope.Task) {
			add("pending scope %q has invalid task id", scope.Task)
		} else if cards, err := filepath.Glob(filepath.Join("..", "..", ".tasks", scope.Task+"-*.md")); err != nil || len(cards) != 1 {
			add("pending scope %s must resolve to one repository task", scope.Task)
		}
		if pendingTasks[scope.Task] {
			add("pending scope task %s is duplicated", scope.Task)
		}
		pendingTasks[scope.Task] = true
		for field, value := range map[string]string{
			"title": scope.Title, "surface": scope.Surface, "owner_note": scope.OwnerNote,
		} {
			if strings.TrimSpace(value) == "" {
				add("pending scope %s is missing %s", scope.Task, field)
			}
		}
	}

	readTools := map[string]bool{}
	for _, name := range fixture.MCPSurface.ReadTools {
		if name == "" {
			add("mcp_surface.read_tools contains an empty name")
		}
		if readTools[name] {
			add("mcp_surface.read_tools duplicates %q", name)
		}
		readTools[name] = true
	}
	writeTools := map[string]bool{}
	for _, name := range fixture.MCPSurface.WriteTools {
		if name == "" {
			add("mcp_surface.write_tools contains an empty name")
		}
		if writeTools[name] {
			add("mcp_surface.write_tools duplicates %q", name)
		}
		if readTools[name] {
			add("MCP tool %q is listed as both read and write", name)
		}
		writeTools[name] = true
	}
	allTools := map[string]string{}
	for name := range readTools {
		allTools[name] = "read"
	}
	for name := range writeTools {
		allTools[name] = "write"
	}
	// Exact names and roles are checked against tools/list. The original
	// 10/16 split describes the baseline, not a limit on mapped tools.
	for tool, actions := range fixture.MCPSurface.Actions {
		if _, ok := allTools[tool]; !ok {
			add("mcp_surface.actions names unknown tool %q", tool)
		}
		if len(actions) == 0 {
			add("mcp_surface.actions[%s] is empty", tool)
		}
		seen := map[string]bool{}
		for _, action := range actions {
			if action == "" {
				add("mcp_surface.actions[%s] contains an empty action", tool)
			}
			if seen[action] {
				add("mcp_surface.actions[%s] duplicates action %q", tool, action)
			}
			seen[action] = true
		}
	}

	opsByID := map[string]inventoryOperation{}
	var fixtureRefs []struct {
		owner string
		ref   string
	}
	for _, op := range fixture.Operations {
		label := op.ID
		if label == "" {
			label = "<empty operation id>"
		}
		if !inventoryIDPattern.MatchString(op.ID) {
			add("operation id %q is not a stable lower-case dotted id", op.ID)
		}
		if _, exists := opsByID[op.ID]; exists {
			add("operation id %q is duplicated", op.ID)
		}
		opsByID[op.ID] = op
		for field, value := range map[string]string{
			"area": op.Area, "operation": op.Operation, "ui_entry": op.UIEntry,
			"method": op.Method, "route": op.Route, "use_case": op.UseCase,
			"side_effect": op.SideEffect, "confirmation": op.Confirmation,
			"validation": op.Validation, "failure": op.Failure,
			"success_test": op.SuccessTest, "error_test": op.ErrorTest,
			"fixture": op.Fixture, "owner_task": op.OwnerTask, "notes": op.Notes,
		} {
			if strings.TrimSpace(value) == "" {
				add("operation %s is missing %s", label, field)
			}
		}
		switch op.Method {
		case "GET", "POST", "PUT", "PATCH", "DELETE":
		default:
			add("operation %s has invalid method %q", label, op.Method)
		}
		if !strings.HasPrefix(op.Route, "/api/v1/") {
			add("operation %s route %q is not an /api/v1/ template", label, op.Route)
		}
		if op.SideEffect != "read" && op.SideEffect != "write" {
			add("operation %s side_effect = %q, want read or write", label, op.SideEffect)
		}
		fixtureRefs = append(fixtureRefs, struct {
			owner string
			ref   string
		}{label, op.Fixture})

		if op.MCPTool == nil || strings.TrimSpace(*op.MCPTool) == "" {
			if op.MCPAction != nil {
				add("operation %s has no mcp_tool but names mcp_action %q", label, inventoryStr(op.MCPAction))
			}
			if op.PendingTask == nil || strings.TrimSpace(*op.PendingTask) == "" {
				add("operation %s is an unowned pending row: missing MCP tool but no pending_task", label)
			} else {
				pt := *op.PendingTask
				if !inventoryTaskPattern.MatchString(pt) {
					add("operation %s pending_task %q must be one four-digit task id", label, pt)
				}
				if !pendingTasks[pt] {
					add("operation %s pending_task %s has no pending scope owner (unowned pending row)", label, pt)
				}
				if op.OwnerTask != pt {
					add("operation %s pending row owner_task %q must equal pending_task %q", label, op.OwnerTask, pt)
				}
			}
		} else {
			tool := *op.MCPTool
			role, ok := allTools[tool]
			if !ok {
				add("operation %s names unknown MCP tool %q", label, tool)
			} else {
				if role == "read" && op.SideEffect != "read" {
					add("operation %s maps read-only MCP tool %s with side_effect %q", label, tool, op.SideEffect)
				}
				if role == "write" && op.SideEffect != "write" {
					add("operation %s maps write MCP tool %s with side_effect %q", label, tool, op.SideEffect)
				}
			}
			actions, multi := fixture.MCPSurface.Actions[tool]
			if multi {
				if op.MCPAction == nil || !inventoryHas(actions, *op.MCPAction) {
					add("operation %s maps multi-action tool %s with invalid mcp_action %q", label, tool, inventoryStr(op.MCPAction))
				}
			} else if op.MCPAction != nil && *op.MCPAction != "" {
				add("operation %s maps single-action tool %s with mcp_action %q, want null", label, tool, *op.MCPAction)
			}
			if op.PendingTask != nil && *op.PendingTask != "" {
				pt := *op.PendingTask
				if !inventoryTaskPattern.MatchString(pt) || !pendingTasks[pt] {
					add("operation %s pending_task %s has no pending scope owner", label, pt)
				}
				if op.OwnerTask != pt {
					add("operation %s owner_task %q must equal pending_task %q", label, op.OwnerTask, pt)
				}
			}
		}
	}

	// Several distinct buttons share a method and path. A route-set check
	// alone still passes if one button disappears from both rows and flows.
	for _, family := range []struct {
		prefix, path string
		actions      []string
	}{
		{"op.changes.preview.", "/api/v1/changes/preview", []string{"single", "batch", "reverse"}},
		{"op.changes.confirm.", "/api/v1/changes/confirm", []string{"single", "batch", "reverse"}},
		{"op.library.anchor.", "/api/v1/library-browser/editions/{id}/reading-anchor", []string{"save", "complete"}},
		{"op.library.bookmark.", "/api/v1/library-browser/editions/{id}/bookmarks", []string{"add", "retire"}},
		{"op.watch.", "/api/v1/library-browser/editions/{id}/watch/{sourceId}", []string{"scan", "pause", "resume", "disconnect", "reconnect", "interval"}},
		{"op.relation.", "/api/v1/relations", []string{"propose", "create_confirmed"}},
		{"op.origin.", "/api/v1/origins", []string{"propose", "create_confirmed"}},
		{"op.catalog.work.", "/api/v1/works", []string{"create", "use_existing", "create_distinct"}},
		{"op.reading.progress.", "/api/v1/editions/{id}/progress", []string{"record", "correct"}},
		{"op.reading.rating.", "/api/v1/editions/{id}/ratings", []string{"record", "correct", "clear"}},
		{"op.reading.intention.", "/api/v1/editions/{id}/intention", []string{"set", "clear"}},
		{"op.reading.consumption.", "/api/v1/editions/{id}/consumption", []string{"set", "clear"}},
		{"op.proposal.", "/api/v1/proposals/decision", []string{"approve", "reject"}},
		{"op.access.preview.", "/api/v1/access/preview", []string{"pause", "resume", "lock", "unlock", "assign"}},
		{"op.artwork.", "/api/v1/artwork/select", []string{"select", "replace"}},
	} {
		for _, action := range family.actions {
			id := family.prefix + action
			if op := opsByID[id]; op.Method != "POST" || op.Route != family.path {
				add("missing action %s on POST %s", id, family.path)
			}
		}
	}
	gapIDs := map[string]bool{}
	usedActions := map[string]map[string]bool{}
	usedTools := map[string]bool{}
	operationTools := map[string]bool{}
	for _, op := range fixture.Operations {
		if op.MCPTool != nil && *op.MCPTool != "" {
			usedTools[*op.MCPTool] = true
			operationTools[*op.MCPTool] = true
			if op.MCPAction != nil && *op.MCPAction != "" {
				if usedActions[*op.MCPTool] == nil {
					usedActions[*op.MCPTool] = map[string]bool{}
				}
				usedActions[*op.MCPTool][*op.MCPAction] = true
			}
		}
	}
	composedTools := map[string]bool{}
	for _, composite := range fixture.ComposedTools {
		label := composite.Tool
		if label == "" {
			label = "<empty composed tool>"
		}
		if composedTools[composite.Tool] {
			add("composed tool %q is duplicated", composite.Tool)
		}
		composedTools[composite.Tool] = true
		if composite.Tool == "" {
			add("composed tool %s has an empty tool name", label)
		} else {
			if role, ok := allTools[composite.Tool]; !ok {
				add("composed tool %s names unknown MCP tool %q", label, composite.Tool)
			} else if role != "read" {
				add("composed tool %s is not declared as a read tool", label)
			}
			if operationTools[composite.Tool] {
				add("composed tool %s is also mapped to an HTTP operation row; do not invent a route for a composition", label)
			}
			usedTools[composite.Tool] = true
		}
		if composite.Kind != "composition" {
			add("composed tool %s has kind %q, want composition", label, composite.Kind)
		}
		if !inventoryTaskPattern.MatchString(composite.OwnerTask) {
			add("composed tool %s owner_task %q must be one four-digit task id", label, composite.OwnerTask)
		} else if cards, err := filepath.Glob(filepath.Join("..", "..", ".tasks", composite.OwnerTask+"-*.md")); err != nil || len(cards) != 1 {
			add("composed tool %s owner_task %s must resolve to one repository task", label, composite.OwnerTask)
		}
		for field, value := range map[string]string{
			"summary": composite.Summary, "success_test": composite.SuccessTest, "error_test": composite.ErrorTest,
		} {
			if strings.TrimSpace(value) == "" {
				add("composed tool %s is missing %s", label, field)
			}
		}
		if len(composite.Components) == 0 {
			add("composed tool %s has no components", label)
		}
		seenComponents := map[string]bool{}
		for _, component := range composite.Components {
			if strings.TrimSpace(component.Role) == "" {
				add("composed tool %s component %q is missing role", label, component.OperationID)
			}
			if component.OperationID == "" {
				add("composed tool %s has a component with an empty operation_id", label)
				continue
			}
			if seenComponents[component.OperationID] {
				add("composed tool %s duplicates component %q", label, component.OperationID)
			}
			seenComponents[component.OperationID] = true
			op, exists := opsByID[component.OperationID]
			if !exists {
				add("composed tool %s component references missing operation %q", label, component.OperationID)
				continue
			}
			if op.PendingTask != nil && *op.PendingTask != "" || op.MCPTool == nil || *op.MCPTool == "" {
				add("composed tool %s component %s is not a mapped verified operation", label, component.OperationID)
			}
			if op.SideEffect != "read" {
				add("composed tool %s component %s is not a read operation", label, component.OperationID)
			}
		}
	}
	for _, gap := range fixture.ToolActionGaps {
		if !inventoryIDPattern.MatchString(gap.ID) || !strings.HasPrefix(gap.ID, "gap.") {
			add("tool action gap id %q is not a stable gap.* id", gap.ID)
		}
		if _, exists := opsByID[gap.ID]; gapIDs[gap.ID] || exists {
			add("tool action gap id %q is duplicated", gap.ID)
		}
		gapIDs[gap.ID] = true
		if _, ok := allTools[gap.Tool]; !ok {
			add("tool action gap %s names unknown tool %q", gap.ID, gap.Tool)
		}
		actions, multi := fixture.MCPSurface.Actions[gap.Tool]
		if multi {
			if gap.Action == nil || !inventoryHas(actions, *gap.Action) {
				add("tool action gap %s names invalid action %q for %s", gap.ID, inventoryStr(gap.Action), gap.Tool)
			} else {
				if usedActions[gap.Tool] == nil {
					usedActions[gap.Tool] = map[string]bool{}
				}
				usedActions[gap.Tool][*gap.Action] = true
			}
		} else if gap.Action != nil && *gap.Action != "" {
			add("tool action gap %s names action %q for single-action tool %s", gap.ID, *gap.Action, gap.Tool)
		}
		if gap.Kind != "missing_http_route" && gap.Kind != "missing_http_scope" {
			add("tool action gap %s has invalid kind %q", gap.ID, gap.Kind)
		}
		for field, value := range map[string]string{
			"use_case": gap.UseCase, "verified_task": gap.VerifiedTask,
			"owner_task": gap.OwnerTask, "description": gap.Description,
			"fixture": gap.Fixture, "success_test": gap.SuccessTest, "error_test": gap.ErrorTest,
		} {
			if strings.TrimSpace(value) == "" {
				add("tool action gap %s is missing %s", gap.ID, field)
			}
		}
		cards, err := filepath.Glob(filepath.Join("..", "..", ".tasks", gap.VerifiedTask+"-*.md"))
		if !inventoryTaskPattern.MatchString(gap.VerifiedTask) || err != nil || len(cards) != 1 || gap.OwnerTask != gap.VerifiedTask {
			add("tool action gap %s needs a matching verified task owner", gap.ID)
		}
		fixtureRefs = append(fixtureRefs, struct {
			owner string
			ref   string
		}{gap.ID, gap.Fixture})
	}
	for tool, role := range allTools {
		if !usedTools[tool] {
			add("MCP %s tool %q is not mapped by any fixture operation", role, tool)
		}
	}
	for tool, actions := range fixture.MCPSurface.Actions {
		for _, action := range actions {
			if !usedActions[tool][action] {
				add("MCP action %s.%s is not accounted for by any operation or tool_action_gap", tool, action)
			}
		}
	}

	for _, ex := range fixture.Exclusions {
		if !inventoryExcludePattern.MatchString(ex.ID) || !strings.HasPrefix(ex.ID, "exclude.") {
			add("exclusion id %q is not a stable exclude.* id", ex.ID)
		}
		switch ex.Category {
		case "browser_mechanics", "machine_only_api":
		default:
			add("exclusion %s has invalid category %q", ex.ID, ex.Category)
		}
		if !strings.HasPrefix(ex.Route, "/api/v1/") {
			add("exclusion %s route %q is not an /api/v1/ path", ex.ID, ex.Route)
		}
		for field, value := range map[string]string{
			"method": ex.Method, "route": ex.Route, "reason": ex.Reason, "owner_task": ex.OwnerTask,
		} {
			if strings.TrimSpace(value) == "" {
				add("exclusion %s is missing %s", ex.ID, field)
			}
		}
	}
	if len(fixture.Operations) == 0 {
		add("operations is empty")
	}
	if len(fixture.Exclusions) == 0 {
		add("exclusions is empty")
	}

	flowIDs := map[string]bool{}
	for _, flow := range fixture.ComposedFlows {
		if !inventoryIDPattern.MatchString(flow.ID) || !strings.HasPrefix(flow.ID, "flow.") {
			add("composed flow id %q is not a stable flow.* id", flow.ID)
		}
		if flowIDs[flow.ID] {
			add("composed flow id %q is duplicated", flow.ID)
		}
		flowIDs[flow.ID] = true
		for field, value := range map[string]string{
			"name": flow.Name, "ui_entry": flow.UIEntry, "promise": flow.Promise,
			"success_test": flow.SuccessTest, "error_test": flow.ErrorTest, "owner_task": flow.OwnerTask,
		} {
			if strings.TrimSpace(value) == "" {
				add("composed flow %s is missing %s", flow.ID, field)
			}
		}
		if len(flow.Steps) == 0 {
			add("composed flow %s has no steps", flow.ID)
		}
		stepPending := map[string]bool{}
		for _, step := range flow.Steps {
			op, exists := opsByID[step]
			if !exists {
				add("composed flow %s references unknown operation %q", flow.ID, step)
				continue
			}
			if op.PendingTask != nil {
				stepPending[*op.PendingTask] = true
			}
		}
		for _, task := range flow.PendingTasks {
			if !pendingTasks[task] {
				add("composed flow %s pending task %s has no pending scope", flow.ID, task)
			}
			if !stepPending[task] {
				add("composed flow %s lists pending task %s but no step maps to it", flow.ID, task)
			}
			delete(stepPending, task)
		}
		for task := range stepPending {
			add("composed flow %s omits pending task %s", flow.ID, task)
		}
	}
	if len(fixture.ComposedFlows) == 0 {
		add("composed_flows is empty")
	}

	edgeIDs := map[string]bool{}
	for _, edge := range fixture.EdgeEvidence {
		if !inventoryIDPattern.MatchString(edge.ID) || !strings.HasPrefix(edge.ID, "edge.") {
			add("edge evidence id %q is not a stable edge.* id", edge.ID)
		}
		if edgeIDs[edge.ID] {
			add("edge evidence id %q is duplicated", edge.ID)
		}
		edgeIDs[edge.ID] = true
		for field, value := range map[string]string{
			"claim": edge.Claim, "evidence": edge.Evidence,
			"success_test": edge.SuccessTest, "error_test": edge.ErrorTest, "owner_task": edge.OwnerTask,
		} {
			if strings.TrimSpace(value) == "" {
				add("edge evidence %s is missing %s", edge.ID, field)
			}
		}
		if len(edge.OperationIDs) == 0 {
			add("edge evidence %s has no operation_ids", edge.ID)
		}
		for _, id := range edge.OperationIDs {
			if _, exists := opsByID[id]; !exists {
				add("edge evidence %s references unknown operation %q", edge.ID, id)
			}
		}
	}

	validRefs := map[string]bool{}
	for id := range opsByID {
		validRefs[id] = true
	}
	for id := range gapIDs {
		validRefs[id] = true
	}
	for _, item := range fixtureRefs {
		if item.ref == "" {
			continue
		}
		if err := inventoryValidateFixtureRef(item.ref, validRefs); err != nil {
			add("operation/gap %s fixture reference: %v", item.owner, err)
		}
	}

	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("web MCP inventory fixture contract failed:\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

func inventoryValidateFixtureRef(ref string, validTargets map[string]bool) error {
	const prefix = "tests/contracts/fixtures/"
	if !strings.HasPrefix(ref, prefix) {
		return fmt.Errorf("%q does not start with %s", ref, prefix)
	}
	rel := strings.TrimPrefix(ref, prefix)
	file, fragment, hasFragment := strings.Cut(rel, "#")
	if file == "" {
		return fmt.Errorf("%q has no fixture file", ref)
	}
	if _, err := os.Stat(filepath.Join("fixtures", file)); err != nil {
		return fmt.Errorf("fixture file %s is missing: %v", file, err)
	}
	if hasFragment && !validTargets[fragment] {
		return fmt.Errorf("fragment %q does not name an operation or gap in this inventory", fragment)
	}
	return nil
}

func inventoryCompareRoutes(fixture *inventoryFixture, registered map[inventoryRouteKey]string) error {
	var problems []string
	fixtureOwners := map[inventoryRouteKey]string{}
	for _, op := range fixture.Operations {
		key := inventoryRouteKey{Method: op.Method, Route: op.Route}
		if _, ok := fixtureOwners[key]; !ok {
			fixtureOwners[key] = "operation " + op.ID
		}
	}
	for _, ex := range fixture.Exclusions {
		key := inventoryRouteKey{Method: ex.Method, Route: ex.Route}
		if owner, ok := fixtureOwners[key]; ok {
			problems = append(problems, fmt.Sprintf("fixture route %s is claimed by both %s and exclusion %s", key.String(), owner, ex.ID))
			continue
		}
		fixtureOwners[key] = "exclusion " + ex.ID
	}
	for _, key := range inventorySortedRouteKeys(registered) {
		if _, ok := fixtureOwners[key]; !ok {
			problems = append(problems, fmt.Sprintf("registered route %s (%s) has no inventory operation or exclusion (mapping dropped?)", key.String(), registered[key]))
		}
	}
	for _, key := range inventorySortedRouteKeys(fixtureOwners) {
		if _, ok := registered[key]; !ok {
			problems = append(problems, fmt.Sprintf("fixture %s references unregistered route %s", fixtureOwners[key], key.String()))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return fmt.Errorf("web MCP inventory route contract failed:\n- %s", strings.Join(problems, "\n- "))
}

func inventorySortedRouteKeys[V any](m map[inventoryRouteKey]V) []inventoryRouteKey {
	keys := make([]inventoryRouteKey, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Route == keys[j].Route {
			return keys[i].Method < keys[j].Method
		}
		return keys[i].Route < keys[j].Route
	})
	return keys
}

func inventoryLiveTools(t *testing.T) map[string]*mcpsdk.Tool {
	t.Helper()
	stateDir := t.TempDir()
	db, err := store.OpenForMaintenance(stateDir)
	if err != nil {
		t.Fatalf("open maintenance state: %v", err)
	}
	if _, err := store.RunMigrations(db.DB()); err != nil {
		db.Close()
		t.Fatalf("run migrations: %v", err)
	}
	srv := mcp.New(app.NewService(db), slog.New(slog.NewTextHandler(io.Discard, nil)))
	srvT, cliT := mcpsdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, srvT) }()
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "web-mcp-inventory-test", Version: "0"}, nil)
	session, err := client.Connect(ctx, cliT, nil)
	if err != nil {
		cancel()
		<-done
		db.Close()
		t.Fatalf("connect in-memory MCP client: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		<-done
		db.Close()
	})
	result, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list live MCP tools: %v", err)
	}
	tools := map[string]*mcpsdk.Tool{}
	for _, tool := range result.Tools {
		if _, exists := tools[tool.Name]; exists {
			t.Fatalf("live MCP tools/list duplicates %q", tool.Name)
		}
		tools[tool.Name] = tool
	}
	return tools
}

func inventoryToolSchemaParts(tool *mcpsdk.Tool) ([]string, map[string]any, []string, error) {
	raw, err := json.Marshal(tool.InputSchema)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("marshal input schema: %w", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, nil, fmt.Errorf("decode input schema: %w", err)
	}
	var required []string
	if rawRequired, ok := doc["required"]; ok {
		list, ok := rawRequired.([]any)
		if !ok {
			return nil, nil, nil, fmt.Errorf("input schema required is not an array")
		}
		for _, item := range list {
			name, ok := item.(string)
			if !ok {
				return nil, nil, nil, fmt.Errorf("input schema required contains a non-string")
			}
			required = append(required, name)
		}
	}
	properties, _ := doc["properties"].(map[string]any)
	var actionEnum []string
	if actionRaw, ok := properties["action"]; ok {
		actionSchema, ok := actionRaw.(map[string]any)
		if !ok {
			return nil, nil, nil, fmt.Errorf("action property schema is not an object")
		}
		rawEnum, ok := actionSchema["enum"]
		if !ok {
			return nil, nil, nil, fmt.Errorf("action property has no enum")
		}
		enumList, ok := rawEnum.([]any)
		if !ok {
			return nil, nil, nil, fmt.Errorf("action enum is not an array")
		}
		for _, item := range enumList {
			value, ok := item.(string)
			if !ok {
				return nil, nil, nil, fmt.Errorf("action enum contains a non-string")
			}
			actionEnum = append(actionEnum, value)
		}
	}
	sort.Strings(required)
	sort.Strings(actionEnum)
	return required, properties, actionEnum, nil
}

func inventoryValidateLiveMCP(t *testing.T, fixture *inventoryFixture, tools map[string]*mcpsdk.Tool) error {
	t.Helper()
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	expected := map[string]string{}
	for _, name := range fixture.MCPSurface.ReadTools {
		expected[name] = "read"
	}
	for _, name := range fixture.MCPSurface.WriteTools {
		expected[name] = "write"
	}
	for _, name := range inventorySortedKeys(tools) {
		if _, ok := expected[name]; !ok {
			add("live MCP tools/list exposes unexpected tool %q; update fixture and mapping", name)
		}
	}
	for _, name := range inventorySortedKeys(expected) {
		role := expected[name]
		tool, ok := tools[name]
		if !ok {
			add("fixture expects MCP %s tool %q, but live tools/list does not expose it", role, name)
			continue
		}
		if strings.TrimSpace(tool.Description) == "" {
			add("live MCP tool %q has an empty description", name)
		}
		if tool.Annotations == nil {
			add("live MCP tool %q has no annotations; cannot verify read-only role", name)
		} else {
			wantReadOnly := role == "read"
			if tool.Annotations.ReadOnlyHint != wantReadOnly {
				add("live MCP tool %q readOnlyHint=%v, fixture role=%s", name, tool.Annotations.ReadOnlyHint, role)
			}
		}
		required, properties, actionEnum, err := inventoryToolSchemaParts(tool)
		if err != nil {
			add("live MCP tool %q schema: %v", name, err)
			continue
		}
		declaredActions, multi := fixture.MCPSurface.Actions[name]
		if multi {
			if len(actionEnum) == 0 {
				add("live multi-action MCP tool %q has no action enum", name)
				continue
			}
			want := append([]string(nil), declaredActions...)
			sort.Strings(want)
			if strings.Join(actionEnum, ",") != strings.Join(want, ",") {
				add("live MCP tool %q action enum = %v, fixture declares %v", name, actionEnum, want)
			}
			if !inventoryHas(required, "action") {
				add("live MCP tool %q action schema does not require action", name)
			}
		} else if len(actionEnum) != 0 || properties["action"] != nil {
			add("live single-action MCP tool %q unexpectedly exposes an action parameter", name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("live MCP surface contract failed:\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

func TestWebMCPInventoryFixtureAndRoutes(t *testing.T) {
	fixture := inventoryLoadFixture(t)
	if err := inventoryValidateFixture(fixture); err != nil {
		t.Fatal(err)
	}
	registered, ignored, err := inventoryRegisteredRoutes()
	if err != nil {
		t.Fatal(err)
	}
	if err := inventoryCompareRoutes(fixture, registered); err != nil {
		t.Fatal(err)
	}

	// A path with GET and POST plus the post-create cover discovery request.
	// Methodless registrations must expand without losing the explicit POST or
	// session methods.
	for _, key := range []inventoryRouteKey{
		{Method: "GET", Route: "/api/v1/changes"},
		{Method: "GET", Route: "/api/v1/changes/{seq}"},
		{Method: "GET", Route: "/api/v1/works"},
		{Method: "POST", Route: "/api/v1/works"},
		{Method: "GET", Route: "/api/v1/works/{id}"},
		{Method: "GET", Route: "/api/v1/editions/{id}"},
		{Method: "POST", Route: "/api/v1/artwork/discover-book"},
		{Method: "GET", Route: "/api/v1/session"},
		{Method: "POST", Route: "/api/v1/session"},
		{Method: "DELETE", Route: "/api/v1/session"},
	} {
		if _, ok := registered[key]; !ok {
			t.Fatalf("registered route set is missing %s", key.String())
		}
	}
	if !inventoryHas(ignored, "/") {
		t.Fatalf("static / fallback was not ignored during route extraction: %v", ignored)
	}
}

func TestWebMCPInventoryLiveMCPSurface(t *testing.T) {
	fixture := inventoryLoadFixture(t)
	if err := inventoryValidateFixture(fixture); err != nil {
		t.Fatal(err)
	}
	tools := inventoryLiveTools(t)
	if err := inventoryValidateLiveMCP(t, fixture, tools); err != nil {
		t.Fatal(err)
	}
}

func TestWebMCPInventoryCounterexamples(t *testing.T) {
	fixture := inventoryLoadFixture(t)
	if err := inventoryValidateFixture(fixture); err != nil {
		t.Fatal(err)
	}
	registered, _, err := inventoryRegisteredRoutes()
	if err != nil {
		t.Fatal(err)
	}

	// Deleting the POST create mapping or the separate post-create cover
	// discovery mapping must fail and name the dropped route in the diagnostic.
	for _, tc := range []struct {
		name   string
		opID   string
		method string
		route  string
	}{
		{
			name:   "shared GET and POST path drops POST create",
			opID:   "op.catalog.work.create",
			method: "POST",
			route:  "/api/v1/works",
		},
		{
			name:   "post-create book cover discovery drops discover-book",
			opID:   "op.artwork.book.discover",
			method: "POST",
			route:  "/api/v1/artwork/discover-book",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clone := inventoryCloneFixture(t, fixture)
			filtered := make([]inventoryOperation, 0, len(clone.Operations)-1)
			removed := false
			for _, op := range clone.Operations {
				// Exercise loss of the entire method/path. The action tests
				// below separately remove just one choice on a shared route.
				if op.Method == tc.method && op.Route == tc.route {
					removed = removed || op.ID == tc.opID
					continue
				}
				filtered = append(filtered, op)
			}
			if !removed {
				t.Fatalf("fixture does not contain operation %s", tc.opID)
			}
			clone.Operations = filtered
			err := inventoryCompareRoutes(clone, registered)
			if err == nil {
				t.Fatalf("removing %s did not fail route contract", tc.opID)
			}
			key := fmt.Sprintf("%s %s", tc.method, tc.route)
			if !strings.Contains(err.Error(), key) {
				t.Fatalf("route contract diagnostic does not name dropped mapping %s:\n%v", key, err)
			}
			if tc.method == "POST" && tc.route == "/api/v1/works" && strings.Contains(err.Error(), "GET /api/v1/works") {
				t.Fatalf("dropping POST /api/v1/works should not blame GET /api/v1/works:\n%v", err)
			}
		})
	}

	// Adding a route-mapped row without an MCP tool and without one valid
	// pending owner must fail the fixture contract, even if every route key is
	// registered.
	for _, tc := range []struct {
		name        string
		pendingTask *string
		ownerTask   string
	}{
		{name: "missing pending task", pendingTask: nil, ownerTask: "0195"},
		{name: "unknown pending owner", pendingTask: inventoryStringPtr("9999"), ownerTask: "9999"},
	} {
		t.Run("unowned pending row: "+tc.name, func(t *testing.T) {
			clone := inventoryCloneFixture(t, fixture)
			clone.Operations = append(clone.Operations, inventoryOperation{
				ID:           "op.test.unowned",
				Area:         "test",
				Operation:    "Unowned pending probe",
				UIEntry:      "/test",
				Method:       "GET",
				Route:        "/api/v1/test",
				UseCase:      "none",
				MCPTool:      nil,
				MCPAction:    nil,
				PendingTask:  tc.pendingTask,
				SideEffect:   "read",
				Confirmation: "none",
				Validation:   "synthetic probe",
				Failure:      "synthetic failure",
				Fixture:      "tests/contracts/fixtures/web_mcp_inventory.json#op.test.unowned",
				OwnerTask:    tc.ownerTask,
				SuccessTest:  "TestWebMCPInventoryCounterexamples",
				ErrorTest:    "TestWebMCPInventoryCounterexamples",
				Notes:        "counterexample row added only to a test copy",
			})
			err := inventoryValidateFixture(clone)
			if err == nil {
				t.Fatal("unowned pending row did not fail fixture contract")
			}
			for _, want := range []string{"op.test.unowned", "pending_task"} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("pending-row diagnostic missing %q:\n%v", want, err)
				}
			}
			if tc.pendingTask != nil && !strings.Contains(err.Error(), *tc.pendingTask) {
				t.Fatalf("pending-row diagnostic missing unknown task %q:\n%v", *tc.pendingTask, err)
			}
		})
	}
}

func inventoryStringPtr(value string) *string { return &value }

func TestWebMCPInventoryEvolution(t *testing.T) {
	expectProblem := func(t *testing.T, f *inventoryFixture, want string) {
		t.Helper()
		if err := inventoryValidateFixture(f); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected diagnostic naming %s, got %v", want, err)
		}
	}
	t.Run("fictional task declared by the fixture itself", func(t *testing.T) {
		f := inventoryLoadFixture(t)
		f.PendingScopes = append(f.PendingScopes, inventoryPendingScope{
			Task: "9999", Title: "Synthetic", OwnerNote: "No card exists", Surface: "probe",
		})
		expectProblem(t, f, "pending scope 9999 must resolve")
	})
	t.Run("flow omits owner of a pending step", func(t *testing.T) {
		f := inventoryLoadFixture(t)
		f.PendingScopes = append(f.PendingScopes, inventoryPendingScope{
			Task: "0195", Title: "Synthetic", OwnerNote: "In-memory probe", Surface: "probe",
		})
		row := f.Operations[0]
		row.ID, row.OwnerTask, row.PendingTask, row.MCPTool = "op.test.pending", "0195", inventoryStringPtr("0195"), nil
		f.Operations = append(f.Operations, row)
		f.ComposedFlows[0].Steps = append(f.ComposedFlows[0].Steps, row.ID)
		expectProblem(t, f, "omits pending task 0195")
	})
	for _, name := range []string{"op.proposal.reject", "op.access.preview.lock", "op.watch.scan", "op.catalog.work.create", "op.catalog.work.use_existing", "op.relation.create_confirmed", "op.origin.create_confirmed", "op.reading.rating.clear", "op.artwork.replace"} {
		t.Run("drop "+name, func(t *testing.T) {
			f := inventoryLoadFixture(t)
			for i, op := range f.Operations {
				if op.ID == name {
					f.Operations = append(f.Operations[:i], f.Operations[i+1:]...)
					break
				}
			}
			expectProblem(t, f, "missing action "+name+" on POST")
		})
	}
	t.Run("composed tool missing component", func(t *testing.T) {
		f := inventoryLoadFixture(t)
		if len(f.ComposedTools) == 0 {
			t.Fatal("fixture has no composed tool to probe")
		}
		f.ComposedTools[0].Components = append(f.ComposedTools[0].Components, inventoryComposedToolComponent{
			OperationID: "op.missing.component", Role: "missing probe",
		})
		expectProblem(t, f, "component references missing operation")
		expectProblem(t, f, "op.missing.component")
	})
	t.Run("composed tool without components", func(t *testing.T) {
		f := inventoryLoadFixture(t)
		if len(f.ComposedTools) == 0 {
			t.Fatal("fixture has no composed tool to probe")
		}
		f.ComposedTools[0].Components = nil
		expectProblem(t, f, "has no components")
	})
	t.Run("composed tool must not invent an HTTP row", func(t *testing.T) {
		f := inventoryLoadFixture(t)
		if len(f.ComposedTools) == 0 {
			t.Fatal("fixture has no composed tool to probe")
		}
		row := f.Operations[0]
		row.ID = "op.test.invented_composite_route"
		row.MCPTool = inventoryStringPtr(f.ComposedTools[0].Tool)
		row.MCPAction = nil
		row.PendingTask = nil
		row.OwnerTask = f.ComposedTools[0].OwnerTask
		f.Operations = append(f.Operations, row)
		expectProblem(t, f, "also mapped to an HTTP operation row")
	})
	t.Run("mapped read tool can extend the baseline", func(t *testing.T) {
		f := inventoryLoadFixture(t)
		tools := inventoryLiveTools(t)
		const name = "synthetic_inventory_extension"
		extra := *tools["get_work"]
		extra.Name = name
		tools[name] = &extra
		if err := inventoryValidateLiveMCP(t, f, tools); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("undeclared tool was not identified: %v", err)
		}
		row := f.Operations[0]
		row.ID, row.SideEffect, row.MCPTool, row.MCPAction = "op.test.extra", "read", inventoryStringPtr(name), nil
		f.Operations = append(f.Operations, row)
		f.MCPSurface.ReadTools = append(f.MCPSurface.ReadTools, name)
		if err := inventoryValidateFixture(f); err != nil {
			t.Fatal(err)
		}
		if err := inventoryValidateLiveMCP(t, f, tools); err != nil {
			t.Fatal(err)
		}
	})
}

func TestWebMCPInventoryEdgeEvidence(t *testing.T) {
	fixture := inventoryLoadFixture(t)
	if err := inventoryValidateFixture(fixture); err != nil {
		t.Fatal(err)
	}
	findOp := func(id string) inventoryOperation {
		t.Helper()
		for _, op := range fixture.Operations {
			if op.ID == id {
				return op
			}
		}
		t.Fatalf("fixture missing operation %s", id)
		return inventoryOperation{}
	}

	// list_releases cannot satisfy watch history: its route is edition-bound
	// imported-event projection, its live schema has no watch/source identity,
	// and watch history is a distinct operation even after 0218 ships.
	releaseList := findOp("op.release.edition.list")
	watchHistory := findOp("op.watch.history")
	if releaseList.MCPTool == nil || *releaseList.MCPTool != "list_releases" {
		t.Fatalf("release edition list tool = %q, want list_releases", inventoryStr(releaseList.MCPTool))
	}
	if watchHistory.MCPTool == nil && inventoryStr(watchHistory.PendingTask) != "0218" {
		t.Fatalf("unmapped watch history must remain assigned to 0218, got %q", inventoryStr(watchHistory.PendingTask))
	}
	if !strings.Contains(watchHistory.Route, "/watch/{sourceId}/history") {
		t.Fatalf("watch history route = %q, want source-scoped history path", watchHistory.Route)
	}
	for _, op := range fixture.Operations {
		if strings.Contains(op.Route, "/watch/") && op.MCPTool != nil && *op.MCPTool == "list_releases" {
			t.Fatalf("operation %s maps source-scoped watch route %s to list_releases", op.ID, op.Route)
		}
	}
	tools := inventoryLiveTools(t)
	listReleasesTool, ok := tools["list_releases"]
	if !ok {
		t.Fatal("live MCP surface has no list_releases tool")
	}
	required, properties, _, err := inventoryToolSchemaParts(listReleasesTool)
	if err != nil {
		t.Fatalf("inspect list_releases schema: %v", err)
	}
	if !inventoryHas(required, "edition_id") {
		t.Fatalf("list_releases required = %v, want edition_id", required)
	}
	propertyNames := inventorySortedKeys(properties)
	if strings.Join(propertyNames, ",") != "cursor,edition_id,limit" {
		t.Fatalf("list_releases properties = %v, want edition-scoped edition_id/limit/cursor only", propertyNames)
	}
	desc := strings.ToLower(listReleasesTool.Description)
	if !strings.Contains(desc, "imported events") || !strings.Contains(desc, "active binding") {
		t.Fatalf("list_releases description does not state imported-event binding projection: %q", listReleasesTool.Description)
	}
	if !strings.Contains(releaseList.Notes, "watcher") {
		t.Fatalf("release edition list notes must explain it cannot answer watcher monitoring: %q", releaseList.Notes)
	}

	// A saved cover URL is a local cache URL, not proof provider bytes remain
	// retrievable. Build a synthetic saved row whose local cache file is
	// absent and verify the view still has a local image URL while retrieving
	// bytes fails; no provider fetch occurs.
	savedImage := findOp("op.artwork.image.get")
	if savedImage.Route != "/api/v1/artwork/{id}/image" {
		t.Fatalf("saved image route = %q", savedImage.Route)
	}
	if !strings.Contains(savedImage.Notes, "local cached bytes") || !strings.Contains(savedImage.Notes, "does not prove") {
		t.Fatalf("saved image mapping does not state local-cache limitation: %q", savedImage.Notes)
	}
	stateDir := t.TempDir()
	db, err := store.OpenForMaintenance(stateDir)
	if err != nil {
		t.Fatalf("open synthetic artwork state: %v", err)
	}
	defer db.Close()
	if _, err := store.RunMigrations(db.DB()); err != nil {
		t.Fatalf("run synthetic artwork migrations: %v", err)
	}
	ctx := context.Background()
	now := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	work, err := db.CreateWork(ctx, now, []store.TitleInput{{
		Text: "Synthetic Cover Proof", Kind: domain.TitleOriginal, Provenance: "manual",
	}})
	if err != nil {
		t.Fatalf("create synthetic work: %v", err)
	}
	localRef := artwork.Ref("manual", "https://example.invalid/synthetic-cover")
	record, err := db.SaveArtwork(ctx, store.ArtworkInput{
		WorkID: work.ID, Provider: "manual", ExternalID: "synthetic-1", Title: "Synthetic Cover Proof",
		SourceURL: "https://example.invalid/synthetic-cover", AttributionURL: "https://example.invalid/",
		Kind: "book", LocalRef: localRef, MIMEType: "image/jpeg", ByteSize: 1, Provenance: "manual",
	}, now, false)
	if err != nil {
		t.Fatalf("save synthetic artwork row: %v", err)
	}
	view := app.ArtworkViewFromStore(record)
	wantImageURL := "/api/v1/artwork/" + view.ID + "/image"
	if view.ImageURL != wantImageURL {
		t.Fatalf("saved artwork image_url = %q, want local URL %q", view.ImageURL, wantImageURL)
	}
	cache, err := artwork.NewCache(stateDir, artwork.DefaultMaxCacheBytes, artwork.DefaultMaxImageBytes)
	if err != nil {
		t.Fatalf("create synthetic artwork cache: %v", err)
	}
	registry, client := artwork.NewDefault()
	service := artwork.NewService(db, registry, client, cache)
	data, _, err := service.ArtworkImage(ctx, record.ID)
	if err == nil || len(data) != 0 {
		t.Fatalf("saved local cover URL unexpectedly retrieved %d bytes without cached file (err=%v); fixture must state URL is not proof of retrievability", len(data), err)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("saved local cover read error = %v, want os.ErrNotExist from the local cache path without provider refetch", err)
	}
	foundEdges := map[string]bool{}
	for _, edge := range fixture.EdgeEvidence {
		if edge.ID == "edge.list_releases_not_watch_history" || edge.ID == "edge.saved_cover_url_not_retrievable" {
			foundEdges[edge.ID] = true
			if !strings.Contains(edge.Claim, "cannot") && !strings.Contains(edge.Claim, "does not prove") {
				t.Fatalf("edge evidence %s claim is not explicit: %q", edge.ID, edge.Claim)
			}
		}
	}
	for _, id := range []string{"edge.list_releases_not_watch_history", "edge.saved_cover_url_not_retrievable"} {
		if !foundEdges[id] {
			t.Fatalf("fixture is missing edge evidence %s", id)
		}
	}
}
