package httpapi

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/HaidaDaniel/media-core/internal/app"
)

func (s *Server) handleChanges(w http.ResponseWriter, r *http.Request) {
	bad := func() { writeError(w, 400, app.NewAppError(app.ErrInvalidArgument, "invalid change query")) }
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		bad()
		return
	}
	var result any
	if id := r.PathValue("seq"); id != "" {
		seq, e := strconv.ParseInt(id, 10, 64)
		if e != nil || len(params) != 0 {
			bad()
			return
		}
		result, err = s.catalog.GetChange(r.Context(), seq)
	} else {
		var q app.TimelineQuery
		fields := map[string]*string{"work_id": &q.WorkID, "edition_id": &q.EditionID, "channel": &q.Channel, "actor": &q.Actor, "type": &q.Operation, "group_id": &q.GroupID, "from": &q.From, "until": &q.Until, "cursor": &q.Cursor, "job_id": &q.JobID}
		for name, vs := range params {
			if len(vs) != 1 {
				bad()
				return
			}
			if name == "limit" {
				q.Limit, err = strconv.Atoi(vs[0])
				if err != nil {
					bad()
					return
				}
				continue
			}
			field := fields[name]
			if field == nil {
				bad()
				return
			}
			*field = vs[0]
		}
		result, err = s.catalog.ListChanges(r.Context(), q)
	}
	if err != nil {
		e := catalogTyped(err)
		writeError(w, e.Code.HTTPStatus(), e)
		return
	}
	writeSuccess(w, result)
}
