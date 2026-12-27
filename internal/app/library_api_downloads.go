package app

import (
	"context"

	"github.com/HaidaDaniel/media-core/internal/library"
)

func (s *Service) BrowserDownloads(ctx context.Context, edition, source string, p library.DownloadPaging) (library.DownloadPlan, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.DownloadPlan{}, err
	}
	plan, err := st.DownloadPlan(ctx, edition, source, p)
	if err != nil {
		return library.DownloadPlan{}, mapLibraryError(err)
	}
	return plan, nil
}

func (s *Service) RequestBrowserDownloads(ctx context.Context, edition, source string, a library.DownloadIntent) (library.DownloadReceipt, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.DownloadReceipt{}, err
	}
	receipt, err := st.RequestDownloads(ctx, edition, source, a)
	if err != nil {
		return library.DownloadReceipt{}, mapAcquisitionError(err)
	}
	return receipt, nil
}
