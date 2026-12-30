package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/HaidaDaniel/media-core/internal/app"
)

func editHandler[I, O any](run func(context.Context, I) (O, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input I
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
		dec.DisallowUnknownFields()
		if r.URL.RawQuery != "" || dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
			writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "expected one edit request"))
			return
		}
		result, err := run(r.Context(), input)
		if err != nil {
			problem := catalogTyped(err)
			writeError(w, problem.Code.HTTPStatus(), problem)
			return
		}
		writeSuccess(w, result)
	}
}
