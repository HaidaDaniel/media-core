package app

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/store"
)

type TimelineQuery struct {
	WorkID    string `json:"work_id,omitempty"`
	EditionID string `json:"edition_id,omitempty"`
	Channel   string `json:"channel,omitempty"`
	Actor     string `json:"actor,omitempty"`
	Operation string `json:"type,omitempty"`
	GroupID   string `json:"group_id,omitempty"`
	JobID     string `json:"job_id,omitempty"`
	From      string `json:"from,omitempty"`
	Until     string `json:"until,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Cursor    string `json:"cursor,omitempty"`
}

type TimelinePage struct {
	Items          []store.ChangeItem `json:"items"`
	NextCursor     string             `json:"next_cursor,omitempty"`
	CoverageSince  string             `json:"coverage_since"`
	LegacyComplete bool               `json:"legacy_complete"`
	HighWater      int64              `json:"high_water"`
}

type timelineCursor struct {
	High   int64  `json:"h"`
	Before int64  `json:"b"`
	Match  string `json:"m"`
}

func timelineToken(q TimelineQuery, high, before int64) string {
	q.Cursor = ""
	body, _ := json.Marshal(struct {
		Query        TimelineQuery
		High, Before int64
	}{q, high, before})
	digest := sha256.Sum256(body)
	raw, _ := json.Marshal(timelineCursor{high, before, base64.RawURLEncoding.EncodeToString(digest[:])})
	return base64.RawURLEncoding.EncodeToString(raw)
}

var timelineUUID = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")
var timelineGroup = regexp.MustCompile("^[A-Z2-7]{26}$")

func timelineOperation(op store.ChangeOperation) bool {
	switch op {
	case "", store.ChangeEntryCreated, store.ChangeEditionAdded, store.ChangeTitles, store.ChangeMetadata, store.ChangeArchived, store.ChangeUnarchived,
		store.ProgressRecorded, store.ProgressRetracted, store.ConsumptionSet, store.IntentionSet, store.RatingSet, store.TagAttached, store.TagDetached,
		store.NoteCreated, store.NoteEdited, store.NoteRetracted, store.ReferenceAdded, store.ReferenceRetired,
		store.RelationCreated, store.RelationConfirmed, store.RelationRevoked, store.RelationReplaced, store.OriginCreated, store.OriginConfirmed, store.OriginRevoked, store.OriginReplaced,
		store.ReleaseBound, store.ReleaseRebound, store.ReleaseRevoked, store.ReleaseImported, store.PublicationRecorded,
		store.CoverSelected, store.CoverRetired, store.CatalogDiscovered, store.SourceChanged, store.RevisionChanged, store.TranslationChanged,
		store.DownloadChanged, store.AcquisitionPolicyChanged, store.WatchChanged, store.BookmarkAdded, store.BookmarkRetired, store.ReadingPositionSet, store.ChapterCompleted:
		return true
	}
	return false
}

func (q *TimelineQuery) normalize() bool {
	if q.Limit == 0 {
		q.Limit = 25
	}
	if q.Limit < 1 || q.Limit > 50 || len(q.Cursor) > 256 || !timelineOperation(store.ChangeOperation(q.Operation)) {
		return false
	}
	for _, id := range []string{q.WorkID, q.EditionID, q.JobID} {
		if id != "" && !timelineUUID.MatchString(id) {
			return false
		}
	}
	if q.GroupID != "" && !timelineGroup.MatchString(q.GroupID) {
		return false
	}
	switch q.Channel {
	case "", "web", "mcp_stdio", "mcp_http", "machine_api", "cli", "runtime", "unknown":
	default:
		return false
	}
	switch q.Actor {
	case "", "shared_owner", "system", "local_process", "unknown":
	default:
		key, ok := strings.CutPrefix(q.Actor, "api_key/")
		if !ok {
			key, ok = strings.CutPrefix(q.Actor, "mcp_client/")
		}
		if !ok || !timelineUUID.MatchString(key) {
			return false
		}
	}
	for _, p := range []*string{&q.From, &q.Until} {
		if *p == "" {
			continue
		}
		v, err := time.Parse(time.RFC3339Nano, *p)
		if err != nil || !strings.HasSuffix(*p, "Z") || v.Nanosecond()%1000000 != 0 {
			return false
		}
		*p = store.InstantKey(v)
	}
	return q.Until == "" || q.From < q.Until
}

func (s *Service) ListChanges(ctx context.Context, q TimelineQuery) (TimelinePage, error) {
	var page TimelinePage
	bad := NewAppError(ErrInvalidArgument, "invalid change filter or cursor")
	if !q.normalize() {
		return page, bad
	}
	high, since, err := s.db.TimelineBoundary(ctx)
	if err != nil {
		return page, mapStoreError(err, MutationBase{})
	}
	var seek timelineCursor
	if q.Cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(q.Cursor)
		if err != nil || json.Unmarshal(raw, &seek) != nil || seek.Before <= 0 || seek.Before > seek.High || seek.High > high || timelineToken(q, seek.High, seek.Before) != q.Cursor {
			return page, bad
		}
		high = seek.High
	}
	rows, err := s.db.Timeline(ctx, store.TimelineFilter{High: high, Before: seek.Before, Limit: q.Limit + 1, WorkID: q.WorkID, EditionID: q.EditionID, JobID: q.JobID, Actor: q.Actor, Channel: q.Channel, Operation: q.Operation, GroupID: q.GroupID, From: q.From, Until: q.Until})
	if err != nil {
		return page, mapStoreError(err, MutationBase{})
	}
	if len(rows) > q.Limit {
		rows = rows[:q.Limit]
		page.NextCursor = timelineToken(q, high, rows[len(rows)-1].Seq)
	}
	page.Items, page.CoverageSince, page.HighWater = rows, since, high
	return page, nil
}

func (s *Service) GetChange(ctx context.Context, seq int64) (store.ChangeDetail, error) {
	if seq <= 0 {
		return store.ChangeDetail{}, NewAppError(ErrInvalidArgument, "expected positive change sequence")
	}
	x, err := s.db.TimelineDetail(ctx, seq)
	if errors.Is(err, sql.ErrNoRows) {
		return x, NewAppError(ErrNotFound, "change not found")
	}
	if err != nil {
		return x, mapStoreError(err, MutationBase{})
	}
	return x, nil
}
