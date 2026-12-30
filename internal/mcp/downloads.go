package mcp

import (
	"context"
	"encoding/json"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/library"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type planInput struct {
	EditionID  string  `json:"edition_id"`
	SourceID   string  `json:"source_id"`
	Page       *int    `json:"page,omitempty"`
	JobsBefore *string `json:"jobs_before,omitempty"`
	RunsBefore *string `json:"runs_before,omitempty"`
}
type downloadSelection struct {
	EditionID string                 `json:"edition_id"`
	SourceID  string                 `json:"source_id"`
	Intent    library.DownloadIntent `json:"intent"`
}
type queueJob struct {
	Provider    string `json:"provider"`
	SourceID    string `json:"source_id"`
	Missing     []int  `json:"missing_chapters,omitempty"`
	Refresh     []int  `json:"refresh_chapters,omitempty"`
	Remove      []int  `json:"remove_chapters,omitempty"`
	MaxAttempts int    `json:"max_attempts,omitempty"`
	Confirm     bool   `json:"confirm"`
}
type policyInput struct {
	app.AcquisitionPolicyRequest
	Confirm bool `json:"confirm"`
}

func init() {
	trackTools("get_download_plan", "request_downloads", "create_download_job", "set_acquisition_policy")
}

// Direct job and policy use the same maximum request size as the two browser writes.
func addBoundedWrite[I, O any](s *Server, tool *sdk.Tool, run func(context.Context, I) (O, error)) {
	AddTool(s, tool, func(ctx context.Context, r *sdk.CallToolRequest, in I) (*sdk.CallToolResult, O, error) {
		var zero O
		if len(r.Params.Arguments) > 1<<20 {
			return Failure(app.NewAppError(app.ErrInvalidArgument, "request too large")), zero, nil
		}
		out, err := run(ctx, in)
		if err != nil {
			return Failure(err), zero, nil
		}
		return nil, out, nil
	})
}

func registerDownloads(s *Server) {
	addServiceTool(s, &sdk.Tool{Name: "get_download_plan", Description: "Read a Narou edition inventory, local coverage, policy, jobs and runs. Page starts at 1. Pass next_jobs as jobs_before or next_runs as runs_before independently. No enqueue.", Annotations: readOnlyAnnotations()}, func(ctx context.Context, in planInput) (library.DownloadPlan, error) {
		p := library.DownloadPaging{Page: 1}
		if in.Page != nil {
			p.Page = *in.Page
		}
		if in.JobsBefore != nil {
			if *in.JobsBefore == "" {
				return library.DownloadPlan{}, app.NewAppError(app.ErrInvalidArgument, "empty job cursor")
			}
			p.JobsBefore = *in.JobsBefore
		}
		if in.RunsBefore != nil {
			if *in.RunsBefore == "" {
				return library.DownloadPlan{}, app.NewAppError(app.ErrInvalidArgument, "empty run cursor")
			}
			p.RunsBefore = *in.RunsBefore
		}
		return s.Service().BrowserDownloads(ctx, in.EditionID, in.SourceID, p)
	})
	AddTool(s, &sdk.Tool{Name: "request_downloads", Description: "Confirm a current plan_id with a new intent_id and confirm=true. Actions all, missing, selected or refresh (up to 500 chapter numbers), retry (job_id and failure_id). Repeat identical intent after a timeout. Jobs are queued only.", Annotations: externalWriteAnnotations()}, func(ctx context.Context, r *sdk.CallToolRequest, in downloadSelection) (*sdk.CallToolResult, library.DownloadReceipt, error) {
		var raw struct {
			Intent json.RawMessage `json:"intent"`
		}
		if !app.ValidWatchBody(r.Params.Arguments) || json.Unmarshal(r.Params.Arguments, &raw) != nil || !app.ValidWatchBody(raw.Intent) {
			return Failure(app.NewAppError(app.ErrInvalidArgument, "invalid download intent")), library.DownloadReceipt{}, nil
		}
		receipt, err := s.Service().RequestBrowserDownloads(ctx, in.EditionID, in.SourceID, in.Intent)
		if err != nil {
			return Failure(err), library.DownloadReceipt{}, nil
		}
		return nil, receipt, nil
	})
	addBoundedWrite(s, &sdk.Tool{Name: "create_download_job", Description: "Confirm manual job creation for a bound source. Explicit missing, refresh or removal chapter IDs. No execution. Use request_downloads for a plan. Read status with get_library_job.", Annotations: externalWriteAnnotations()}, func(ctx context.Context, in queueJob) (jobStatusView, error) {
		if !in.Confirm {
			return jobStatusView{}, app.NewAppError(app.ErrInvalidArgument, "confirm manual job")
		}
		req := app.CreateDownloadJobRequest{Provider: in.Provider, SourceID: in.SourceID, MissingChapters: in.Missing, RefreshChapters: in.Refresh, RemoveChapters: in.Remove, Trigger: "manual", MaxAttempts: in.MaxAttempts}
		j, err := s.Service().CreateLibraryDownloadJob(ctx, req, "browser-owner")
		if err != nil {
			return jobStatusView{}, err
		}
		return projectJob(j), nil
	})
	addBoundedWrite(s, &sdk.Tool{Name: "set_acquisition_policy", Description: "Confirm manual or automatic acquisition mode and explicit enabled flag for one source. An enabled external worker can act on this policy.", Annotations: externalWriteAnnotations()}, func(ctx context.Context, in policyInput) (library.AcquisitionPolicy, error) {
		if !in.Confirm || in.Enabled == nil {
			return library.AcquisitionPolicy{}, app.NewAppError(app.ErrInvalidArgument, "confirm mode and enabled")
		}
		return s.Service().SetAcquisitionPolicy(ctx, in.AcquisitionPolicyRequest)
	})
}
