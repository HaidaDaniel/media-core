package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/HaidaDaniel/media-core/internal/buildinfo"
)

// ExportFormatName is the format marker of the readable v1 export document.
// It is deliberately distinct from the backup archive marker
// ("media-core-snapshot-v1"): an export is a portable, human-readable
// projection of the state and is never a valid restore input.
const ExportFormatName = "media-core-export-v1"

// ExportApp is the build identity that produced the document.
type ExportApp struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
	GoVersion string `json:"go_version"`
}

// ExportTable is one exported table in its stable row order. Domain rows retain IDs, provenance and the full observation history.
// Internal tables expose only a stable public projection.
type ExportTable struct {
	Name string           `json:"name"`
	Rows []map[string]any `json:"rows"`
}

// ExportDocument is the versioned readable export. The registry of exported
// tables lives in this package so later capabilities can extend the set
// without touching the writers; the document schema evolves by adding
// tables, never by changing the shape of the document.
type ExportDocument struct {
	Format    string        `json:"format"`
	CreatedAt time.Time     `json:"created_at"`
	App       ExportApp     `json:"app"`
	Schema    int           `json:"schema"`
	Tables    []ExportTable `json:"tables"`
}

// exportTableRegistry is the initial export registry: every current schema
// table with the column list that gives a stable, total row order. Entity
// rows order by their id; observation rows order by the same
// (observed_at, recorded_at, id) tuple the application itself uses to pick
// the current value, so the export reads in record order; note revisions
// order by their per-note revision counter. Task 0047 extends the registry
// for later domain/import tables and checks full coverage.
var exportTableRegistry = []struct {
	Name    string
	OrderBy string
}{
	{"works", "id"},
	{"work_titles", "id"},
	{"work_catalog_links", "work_id, kind, external_id"},
	{"editions", "id"},
	{"edition_titles", "id"},
	{"publication_observations", "observed_at, recorded_at, id"},
	{"external_identities", "id"},
	{"mutation_journal", "request_id"},
	{"change_log", "seq"},
	{"change_proposals", "seq"},
	{"catalog_changes", "seq"},
	{"link_changes", "seq"},
	{"discovery_links", "seq, kind, external_id"},
	{"catalog_title_changes", "seq, target, title_id"},
	{"consumption_observations", "observed_at, recorded_at, id"},
	{"progress_observations", "observed_at, recorded_at, id"},
	{"intention_observations", "observed_at, recorded_at, id"},
	{"tags", "id"},
	{"tag_assignments", "id"},
	{"notes", "id"},
	{"note_revisions", "note_id, revision"},
	{"rating_observations", "observed_at, recorded_at, id"},
	{"external_references", "id"},
	{"media_relations", "id"},
	{"origin_claims", "id"},
	{"import_events", "id"},
	{"import_bindings", "id"},
	{"work_artwork", "id"},
	{"content_sources", "id"},
	{"content_revisions", "source_id, revision_id"},
	{"content_chapters", "source_id, revision_id, number"},
	{"chapter_keys", "source_id, number"},
	{"reader_bookmarks", "edition_id, created_revision"},
	{"reading_anchors", "edition_id, revision"},
	{"completed_chapters", "edition_id, source_id, chapter_key"},
	{"chapter_order", "source_id, revision_id, generation, position"},
	{"translation_versions", "id"},
	{"translation_chapters", "version_id, number"},
	{"chapter_publications", "seq"},
	{"content_changes", "seq"},
	{"api_keys", "id"},
	{"mcp_clients", "id"},
	{"mcp_policy", "id"},
	{"mcp_work_locks", "work_id"},
	{"mcp_policy_events", "seq"},
	{"mcp_denials", "seq"},
	{"api_audit", "recorded_at, id"},
	{"download_jobs", "id"},
	{"acquisition_policies", "provider, source_id"},
	{"acquisition_runs", "id"},
	{"acquisition_remote_chapters", "provider, source_id, number"},
	{"acquisition_event_state", "event_id"},
	{"watch_links", "producer, watch_id"},
	{"watch_changes", "seq"},
	{"watch_inbox", "seq"},
	{"watch_inventory_heads", "producer, watch_id"},
	{"watch_inventory_changes", "seq"},
	{"watch_replay", "producer, watch_id"},
	{"watch_download_targets", "producer, watch_id, number"},
	{"watch_event_conflicts", "producer, watch_id"},
	{"schema_migrations", "version"},
}

// Rows sums the exported rows across every table.
func (d ExportDocument) Rows() int64 {
	var n int64
	for _, t := range d.Tables {
		n += int64(len(t.Rows))
	}
	return n
}

// Export writes one versioned readable export document to w. Every table is
// read inside a single read-only transaction, which fixes the WAL read
// snapshot: the document reflects one consistent moment and never mixes a
// partially committed write. A read-only BEGIN is deferred, so in WAL mode
// the export never takes the write lock and coexists with a live writer;
// the snapshot is fixed at the first read. User values are exported verbatim, including values
// written by earlier builds. Private operational columns stay in backups.
func (s *Service) Export(ctx context.Context, w io.Writer) (ExportDocument, error) {
	tx, err := s.db.DB().BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return ExportDocument{}, fmt.Errorf("app: begin export snapshot: %w", err)
	}
	doc := ExportDocument{
		Format:    ExportFormatName,
		CreatedAt: time.Now().UTC(),
		App: ExportApp{
			Version:   buildinfo.Get().Version,
			Commit:    buildinfo.Get().Commit,
			BuildTime: buildinfo.Get().BuildTime,
			GoVersion: buildinfo.Get().GoVersion,
		},
		Tables: []ExportTable{},
	}
	for _, table := range exportTableRegistry {
		rows, err := exportTableRows(tx, table.Name, table.OrderBy)
		if err != nil {
			_ = tx.Rollback()
			return ExportDocument{}, fmt.Errorf("app: export table %s: %w", table.Name, err)
		}
		doc.Tables = append(doc.Tables, ExportTable{Name: table.Name, Rows: rows})
	}
	if err := tx.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&doc.Schema); err != nil {
		_ = tx.Rollback()
		return ExportDocument{}, fmt.Errorf("app: export schema version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ExportDocument{}, fmt.Errorf("app: end export snapshot: %w", err)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return doc, fmt.Errorf("app: write export document: %w", err)
	}
	return doc, nil
}

// exportTableRows reads one table inside the caller's snapshot transaction
// in the registry's stable order. Explicit projections exclude credential
// hashes, transport payloads, private replay details and diagnostics.
func exportTableRows(tx *sql.Tx, name, orderBy string) ([]map[string]any, error) {
	columns := "*"
	switch name {
	case "change_proposals":
		columns = "seq,proposer,profile,created_at,expires_at,plan,status,reviewer,decided_at,reason,receipt"
	case "change_log":
		columns = "seq,format,recorded_at,channel,actor,origin,request_id,group_id,part,operation,work_id,edition_id,before_revision,after_revision,record_id,before_known,before_id,after_id,outcome,undo,reverses_seq"
	case "mcp_clients":
		columns = "id,profile,revision,created_at,expires_at,revoked_at"
	case "api_keys":
		columns = "id,name,scopes,created_at,revoked_at"
	case "api_audit":
		columns = "id,api_key_id,scope,method,status,recorded_at"
	case "mutation_journal":
		columns = "operation,created_at"
	case "import_events":
		columns = "id,event_id,schema_version,event_type,namespace,publication_id,external_work_ref,release_id,release_number,release_title,release_url,current_count,count_delta,source_time,detection_time,work_hint,edition_hint,created_at"
	case "watch_inbox":
		columns = "seq,producer,watch_id,event_id,metadata_done,acquisition_done"
	case "download_jobs":
		columns = "id,provider,source_id,status,created_at,updated_at,completed_at,attempts,max_attempts,trigger,published_revision"
	case "acquisition_event_state":
		columns = "event_id,status,job_id,processed_at"
	case "acquisition_runs":
		columns = "id,job_id,provider,source_id,status,attempt,started_at,finished_at,published_revision"
	}
	rows, err := tx.Query("SELECT " + columns + " FROM " + name + " ORDER BY " + orderBy)
	if err != nil {
		return nil, fmt.Errorf("store: query export table: %w", err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("store: export table columns: %w", err)
	}
	out := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, fmt.Errorf("store: scan export row: %w", err)
		}
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			row[col] = exportValue(vals[i])
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: read export rows: %w", err)
	}
	return out, nil
}

// exportValue normalizes the driver's scalar set for stable JSON: blobs
// render as their UTF-8 text (the schema is text-only), everything else
// keeps its native JSON shape.
func exportValue(v any) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}
