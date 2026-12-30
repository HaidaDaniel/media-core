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
	usage := &runtime.ExitCodeError{Exit: ExitUsage, Err: errors.New("usage: media-core mcp-client issue --name NAME [--profile full|admin|reader|assistant|editor] [--expires-at RFC3339] | list | rotate ID [--name NAME] | revoke ID | access [status | pause | resume | lock WORK | unlock WORK | assign CLIENT PROFILE]")}
	c := new(libCommand)
	rest, err := c.parseCommon(args)
	if err != nil || len(rest) == 0 {
		return usage
	}
	action, rest := rest[0], rest[1:]
	if action == "access" {
		svc, db, err := c.service()
		if err != nil {
			return libExitError(err)
		}
		defer db.Close()
		ctx := commandContext()
		if len(rest) == 0 || len(rest) == 1 && rest[0] == "status" {
			v, err := svc.AccessStatus(ctx, "")
			if err != nil {
				return libExitError(err)
			}
			return writeEnvelope(out, v, nil)
		}
		change := store.PolicyChange{Action: rest[0]}
		switch {
		case len(rest) == 1 && (change.Action == "pause" || change.Action == "resume"):
		case len(rest) == 2 && (change.Action == "lock" || change.Action == "unlock"):
			change.WorkID = rest[1]
		case len(rest) == 3 && change.Action == "assign":
			change.ClientID, change.Profile = rest[1], rest[2]
		default:
			return usage
		}
		preview, err := svc.PreviewAccess(ctx, change)
		if err != nil {
			return libExitError(err)
		}
		event, err := svc.ConfirmAccess(ctx, app.AccessConfirmation{Preview: preview, Confirm: true})
		if err != nil {
			return libExitError(err)
		}
		return writeEnvelope(out, event, nil)
	}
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
