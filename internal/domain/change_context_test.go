package domain

import (
	"context"
	"testing"
)

func TestChangeContextIsolation(t *testing.T) {
	root := context.Background()
	c := ChangeFrom(root)
	if c.Channel != "unknown" || c.Actor != "unknown" || c.Origin != "unknown" {
		t.Fatal(c)
	}
	ctx := Command(root, CLI)
	a := ChangeFrom(ctx)
	if a.Actor != "local_process" || a.Channel != CLI || len(a.RequestID) != 26 || len(a.GroupID) != 26 || a.RequestID == a.GroupID {
		t.Fatal(a)
	}
	a.Actor = "claimed"
	if ChangeFrom(ctx).Actor != "local_process" {
		t.Fatal("snapshot mutation leaked")
	}
	for _, test := range []struct {
		ctx  context.Context
		want string
	}{{AsImport(ctx), "import"}, {AsImport(AsAutomation(ctx)), "automation"}, {ctx, "command"}} {
		v := ChangeFrom(test.ctx)
		if v.Origin != test.want || v.RequestID != a.RequestID || v.GroupID != a.GroupID || v.Channel != CLI {
			t.Fatal(v)
		}
	}
	if ChangeFrom(Command(ctx, "bogus")) != c || ChangeFrom(MachineCommand(ctx, "")) != c {
		t.Fatal("unknown origin inherited authority")
	}
	if sys := ChangeFrom(Command(root, Runtime)); sys.Actor != "system" || sys.Origin != "automation" {
		t.Fatal(sys)
	}
}
