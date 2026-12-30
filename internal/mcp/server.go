package mcp

import (
	"context"
	"errors"
	"io"
	"log/slog"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/buildinfo"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/HaidaDaniel/media-core/internal/watcher"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server adapts the MCP protocol to the shared service. It owns the
// protocol lifecycle and the tool registration seam; the tools themselves
// are domain capabilities that later tasks register through AddTool, each
// calling the shared service and rendering outcomes with Result and
// Failure.
type Server struct {
	service *app.Service
	srv     *mcpsdk.Server
	runtime RuntimeConfig
	watcher *watcher.Client
	artwork *artworkRuntime
	books   bookTransfer
	inbox   inboxChoices
}

// registeredTools is the tool surface the server exposes, recorded at
// package initialization (before any test or server run) by each tool
// group's init. The subprocess test asserts the live tools/list against
// this list, so a new tool group records its names where its tools are
// defined, and the assertion fails if the live surface and the recorded
// surface ever diverge.
var registeredTools = []string{}

func trackTools(names ...string) { registeredTools = append(registeredTools, names...) }

// New builds the MCP server over the shared service. The logger receives
// every protocol diagnostic and must write to a stream that is not the
// protocol output, which carries frames only.
func New(service *app.Service, logger *slog.Logger) *Server {
	return NewWithRuntime(service, logger, RuntimeConfig{})
}

// NewWithRuntime builds the MCP server with local runtime configuration
// flags reported by get_library_status. The flags are local settings; no
// remote service is contacted at construction or tools/list time.
func NewWithRuntime(service *app.Service, logger *slog.Logger, runtime RuntimeConfig) *Server {
	impl := &mcpsdk.Implementation{
		Name:        "media-core",
		Title:       "media-core",
		Description: "Personal media library over MCP stdio and HTTP.",
		Version:     buildinfo.Get().Version,
	}
	opts := &mcpsdk.ServerOptions{Logger: logger}
	if logger == nil {
		opts.Logger = slog.Default()
	}
	s := &Server{service: service, srv: mcpsdk.NewServer(impl, opts), runtime: runtime}
	s.srv.AddReceivingMiddleware(omitFailedOutput)
	RegisterLibraryTools(s)
	RegisterInventoryTools(s)
	RegisterWatchReadTools(s)
	registerWatchCommands(s)
	RegisterBookStatusTools(s)
	RegisterReaderTools(s)
	registerReadingPositions(s)
	registerBookExport(s)
	RegisterArtworkReadTools(s)
	registerArtworkCommands(s)
	RegisterCatalogWriteTools(s)
	RegisterReadingTools(s)
	RegisterAnnotationTools(s)
	RegisterRelationTools(s)
	RegisterActivityTools(s)
	RegisterTimelineTools(s)
	registerEditTools(s)
	registerAccess(s)
	registerProposals(s)
	RegisterImportTools(s)
	registerInbox(s)
	registerDownloads(s)
	registerTranslations(s)
	return s
}

// Service exposes the shared service for tool registration.
func (s *Server) Service() *app.Service { return s.service }

// WithWatcher attaches the validated configured Watcher client. A nil
// client keeps the read tools explicitly watcher_disabled; construction
// and tools/list make no network request.
func (s *Server) WithWatcher(c *watcher.Client) *Server {
	s.watcher = c
	return s
}

type transportKey struct{}
type clientKey struct{}

// AddTool registers a typed tool handler on the server. It is the only
// seam through which domain capabilities reach the protocol: the handler
// calls the shared service and renders the outcome with Result or
// Failure.
func AddTool[In, Out any](s *Server, t *mcpsdk.Tool, h mcpsdk.ToolHandlerFor[In, Out]) {
	mcpsdk.AddTool(s.srv, t, func(ctx context.Context, req *mcpsdk.CallToolRequest, in In) (*mcpsdk.CallToolResult, Out, error) {
		channel, _ := ctx.Value(transportKey{}).(domain.Channel)
		if client, ok := ctx.Value(clientKey{}).(store.ClientProfile); ok && channel == domain.MCPHTTP {
			ctx = store.WithClient(domain.ClientCommand(ctx, client.ID), client)
		} else {
			ctx = domain.Command(ctx, channel)
		}
		release, err := s.service.PermitMCP(ctx, s.access(ctx, t.Name, in))
		if err != nil {
			var zero Out
			return Failure(err), zero, nil
		}
		defer release()
		return h(ctx, req, in)
	})
}

// Run serves the MCP protocol over in and out until the client closes in,
// the context is canceled, or the protocol fails. in and out are the
// process stdio streams; a clean client EOF ends the session without
// error.
func (s *Server) Run(ctx context.Context, in io.ReadCloser, out io.WriteCloser) error {
	return s.Serve(ctx, &mcpsdk.IOTransport{Reader: in, Writer: out})
}

// Serve runs the protocol over an arbitrary SDK transport (the stdio
// streams in production, an in-memory pipe in tests).
func (s *Server) Serve(ctx context.Context, t mcpsdk.Transport) error {
	err := s.srv.Run(context.WithValue(stdioExportContext(ctx), transportKey{}, domain.MCPStdio), t)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}
