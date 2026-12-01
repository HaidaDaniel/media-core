package library

import (
	"encoding/json"
	"os"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func domainNewUUID() (string, error)                 { return domain.NewUUID() }
func marshalJSON(v any) ([]byte, error)              { return json.Marshal(v) }
func osMkdirTemp(dir, prefix string) (string, error) { return os.MkdirTemp(dir, prefix) }
