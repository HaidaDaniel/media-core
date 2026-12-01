package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/runtime"
)

func init() {
	runtime.RegisterCommand("api-key", runAPIKey)
}

const apiKeyUsage = "usage: media-core api-key create --name <name> --scope <scope[,scope]> | list | revoke <id>"

// runAPIKey manages scoped machine credentials for the Library API. A created
// key is printed once; only its hash is stored.
func runAPIKey(args []string, out io.Writer) error {
	c := &libCommand{}
	rest, err := c.parseCommon(args)
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: err}
	}
	if len(rest) == 0 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core api-key: missing subcommand; %s", apiKeyUsage)}
	}
	svc, db, err := c.service()
	if err != nil {
		return libExitError(err)
	}
	defer db.Close()
	ctx := context.Background()
	switch rest[0] {
	case "create":
		return apiKeyCreate(ctx, svc, rest[1:], out)
	case "list":
		if len(rest) != 1 {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core api-key list takes no arguments")}
		}
		keys, err := svc.ListAPIKeys(ctx)
		if err != nil {
			return libExitError(err)
		}
		return writeEnvelope(out, map[string]any{"keys": keys}, nil)
	case "revoke":
		if len(rest) != 2 {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core api-key revoke requires one id")}
		}
		key, err := svc.RevokeAPIKey(ctx, rest[1])
		if err != nil {
			return writeEnvelope(out, nil, libTyped(err))
		}
		return writeEnvelope(out, key, nil)
	default:
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core api-key: unknown subcommand %q; %s", rest[0], apiKeyUsage)}
	}
}

func apiKeyCreate(ctx context.Context, svc *app.Service, args []string, out io.Writer) error {
	var name string
	var scopes []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name", "--scope":
			if i+1 >= len(args) {
				return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core api-key create: %s requires a value", args[i])}
			}
			i++
			if args[i-1] == "--name" {
				name = args[i]
			} else {
				for _, scope := range strings.Split(args[i], ",") {
					if scope = strings.TrimSpace(scope); scope != "" {
						scopes = append(scopes, scope)
					}
				}
			}
		default:
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core api-key create: unknown argument %q", args[i])}
		}
	}
	if name == "" || len(scopes) == 0 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core api-key create requires --name and --scope; %s", apiKeyUsage)}
	}
	secret, err := svc.CreateAPIKey(ctx, name, scopes)
	if err != nil {
		return writeEnvelope(out, nil, libTyped(err))
	}
	return writeEnvelope(out, secret, nil)
}
