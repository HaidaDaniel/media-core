package contracts

import (
	"slices"
	"strings"
	"testing"
)

// A route-only comparison cannot distinguish two actions on the same POST.
func TestWebMCPBaseline(t *testing.T) {
	f := inventoryLoadFixture(t)
	confirmed := map[string]string{"op.relation.create_confirmed": "write_relation", "op.origin.create_confirmed": "write_origin"}
	for _, op := range f.Operations {
		if op.PendingTask != nil || inventoryStr(op.MCPTool) == "" {
			t.Errorf("missing MCP operation %s", op.ID)
		}
		if name := confirmed[op.ID]; name != "" && (inventoryStr(op.MCPTool) != name || inventoryStr(op.MCPAction) != "create_confirmed") {
			t.Errorf("missing atomic confirmation for %s", op.ID)
		}
	}
	for _, flow := range f.ComposedFlows {
		if len(flow.PendingTasks) != 0 {
			t.Errorf("%s pending %v", flow.ID, flow.PendingTasks)
		}
	}
	for name := range confirmed {
		missing := inventoryCloneFixture(t, f)
		missing.Operations = slices.DeleteFunc(missing.Operations, func(op inventoryOperation) bool { return op.ID == name })
		err := inventoryValidateFixture(missing)
		if err == nil || !strings.Contains(err.Error(), "missing action "+name+" on POST") {
			t.Fatalf("omitted %s went undetected: %v", name, err)
		}
		t.Logf("detected omission of %s with POST still present", name)
	}
	t.Logf("%d mapped web operations, %d additional MCP scopes", len(f.Operations), len(f.ToolActionGaps))
}
