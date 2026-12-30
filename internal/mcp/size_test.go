package mcp

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Exercise the smallest required shape on an empty, disconnected library.
// Deliberately leave confirmations off and optional fields absent.
func sizeArgument(schema map[string]any) any {
	if vals, ok := schema["enum"].([]any); ok {
		return vals[0]
	}
	switch schema["type"] {
	case "object":
		out := map[string]any{}
		required, _ := schema["required"].([]any)
		for _, v := range required {
			k := v.(string)
			out[k] = sizeArgument(schema["properties"].(map[string]any)[k].(map[string]any))
		}
		return out
	case "array":
		a := []any{}
		n, _ := schema["minItems"].(float64)
		for range int(n) {
			a = append(a, sizeArgument(schema["items"].(map[string]any)))
		}
		return a
	case "boolean":
		return false
	case "integer", "number":
		return 1
	case "string":
		return "fixture"
	}
	return nil
}

type sizeLimit struct {
	descriptor, result int
	outcome            string
}

func toolBudgets(t *testing.T) map[string]sizeLimit {
	t.Helper()
	data, err := os.ReadFile("../../docs/engineering/mcp-tool-sizes.md")
	if err != nil {
		t.Fatal(err)
	}
	caps := map[string]sizeLimit{}
	for _, line := range strings.Split(string(data), "\n") {
		cols := strings.Split(strings.Trim(line, "| "), " | ")
		if len(cols) != 10 || cols[0] == "Tool" || cols[0] == "---" {
			continue
		}
		d, errD := strconv.Atoi(cols[8])
		r, errR := strconv.Atoi(cols[9])
		if errD != nil || errR != nil || caps[cols[0]].descriptor != 0 {
			t.Fatalf("bad budget %q", line)
		}
		caps[cols[0]] = sizeLimit{d, r, cols[7]}
	}
	return caps
}

func TestMCPToolSizes(t *testing.T) {
	dir := t.TempDir()
	initDatabase(t, dir)
	p := startMCPChild(t, "TestMCPServer", dir)
	p.initialize(t)
	raw := p.listTools(t).Result
	env := openInventoryEnv(t, "", "", false, RuntimeConfig{}, true)
	h := New(env.svc, nil).StreamableHTTP(HTTPOptions{SecretReader: func() ([]byte, error) { return []byte("fixture"), nil }})
	r := httptest.NewRequest("POST", "http://127.0.0.1:8787/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`))
	r.Header.Set("Authorization", "Bearer fixture")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var other rpcMessage
	if err := json.Unmarshal(w.Body.Bytes(), &other); err != nil || string(other.Result) != string(raw) {
		t.Fatalf("stdio/HTTP descriptors differ, HTTP %d, bytes %d vs %d, %v", w.Code, len(other.Result), len(raw), err)
	}
	var list struct{ Tools []json.RawMessage }
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	caps := toolBudgets(t)
	for i, descriptor := range list.Tools {
		var tool struct {
			Name, Description         string
			InputSchema, OutputSchema json.RawMessage
		}
		if err := json.Unmarshal(descriptor, &tool); err != nil {
			t.Fatal(err)
		}
		var schema map[string]any
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Fatal(err)
		}
		args := sizeArgument(schema).(map[string]any)
		encoded, err := json.Marshal(args)
		if err != nil {
			t.Fatal(err)
		}
		p.write(t, fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, i+3, tool.Name, encoded))
		msg := p.read(t)
		var call struct {
			IsError           bool
			Content           []struct{ Text string }
			StructuredContent json.RawMessage
		}
		if err := json.Unmarshal(msg.Result, &call); err != nil || len(call.Content) == 0 {
			t.Errorf("%s args %s result %v err %v", tool.Name, encoded, msg.Error, err)
			continue
		}
		outcome := "ok"
		if call.IsError {
			outcome = "error"
			var failure struct {
				Code    string
				Message string
			}
			if err := json.Unmarshal([]byte(call.Content[0].Text), &failure); err != nil || failure.Code == "" || failure.Message == "" || call.StructuredContent != nil {
				t.Errorf("%s lost typed failure or included placeholder success", tool.Name)
			}
		} else if len(tool.OutputSchema) > 0 && call.StructuredContent == nil {
			t.Errorf("%s lost structured result", tool.Name)
		}
		cap, ok := caps[tool.Name]
		if !ok || len(descriptor) > cap.descriptor || len(msg.Result) > cap.result || outcome != cap.outcome {
			t.Errorf("%s descriptor %d result %d outcome %s vs budget %+v", tool.Name, len(descriptor), len(msg.Result), outcome, cap)
		}
		delete(caps, tool.Name)
		t.Logf("size %s %d %d %d %d %s %d", tool.Name, len(tool.Description), len(tool.InputSchema), len(tool.OutputSchema), len(msg.Result), outcome, len(descriptor))
	}
	if len(caps) != 0 {
		t.Errorf("missing tools %v", caps)
	}
	p.stdin.Close()
	if err := p.cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}
