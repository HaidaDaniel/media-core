package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"github.com/HaidaDaniel/media-core/internal/app"
	"io"
	"time"

	"github.com/HaidaDaniel/media-core/internal/runtime"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func init() { runtime.RegisterCommand("mcp-client", runClient) }

func runClient(args []string, out io.Writer) error {
	usage := &runtime.ExitCodeError{Exit: ExitUsage, Err: errors.New("usage: media-core mcp-client issue --name NAME [--profile full|admin] [--expires-at RFC3339] | list | rotate ID [--name NAME] | revoke ID")}
	c := new(libCommand)
	rest, err := c.parseCommon(args)
	if err != nil || len(rest) == 0 {
		return usage
	}
	action, rest := rest[0], rest[1:]
	var client store.ClientProfile
	var expiry string
	f := flag.NewFlagSet("mcp-client", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	switch action {
	case "issue":
		f.StringVar(&client.Profile, "profile", "full", "")
		f.StringVar(&expiry, "expires-at", "", "")
	case "list":
	case "rotate", "revoke":
		if len(rest) < 1 {
			return usage
		}
		client.ID, rest = rest[0], rest[1:]
	default:
		return usage
	}
	if action == "issue" || action == "rotate" {
		f.StringVar(&client.Name, "name", "", "")
	}
	if f.Parse(rest) != nil || f.NArg() != 0 {
		return usage
	}
	if action == "issue" && client.Profile == "" {
		return usage
	}
	var hasExpiry bool
	f.Visit(func(v *flag.Flag) {
		if v.Name == "expires-at" {
			hasExpiry = true
		}
	})
	if hasExpiry {
		when, err := time.Parse(time.RFC3339, expiry)
		if err != nil {
			return usage
		}
		epoch := when.Unix()
		client.ExpiresAt = &epoch
	}
	_, db, err := c.service()
	if err != nil {
		return libExitError(err)
	}
	defer db.Close()
	ctx := commandContext()
	if action == "list" {
		rows, err := db.Clients(ctx)
		if err != nil {
			return libExitError(err)
		}
		return writeEnvelope(out, map[string]any{"clients": rows}, nil)
	}
	row, key, err := db.ManageClient(ctx, action, client)
	if err != nil {
		return libExitError(err)
	}
	return json.NewEncoder(out).Encode(app.Success(struct {
		store.ClientProfile
		Key string `json:"key,omitempty"`
	}{row, key}))
}
