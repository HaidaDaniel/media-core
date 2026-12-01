package acquisition

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// canonicalJSON renders the request hash input the downloader protocol
// expects: recursively sorted object keys, no whitespace, JSON scalars.
func canonicalJSON(value any) (string, error) {
	switch v := value.(type) {
	case nil:
		return "null", nil
	case string:
		return jsonString(v), nil
	case bool:
		if v {
			return "true", nil
		}
		return "false", nil
	case int:
		return strconv.Itoa(v), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case []int:
		items := make([]string, len(v))
		for i, n := range v {
			items[i] = strconv.Itoa(n)
		}
		return "[" + join(items) + "]", nil
	case []string:
		items := make([]string, len(v))
		for i, s := range v {
			items[i] = jsonString(s)
		}
		return "[" + join(items) + "]", nil
	case []any:
		items := make([]string, len(v))
		for i, item := range v {
			raw, err := canonicalJSON(item)
			if err != nil {
				return "", err
			}
			items[i] = raw
		}
		return "[" + join(items) + "]", nil
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			raw, err := canonicalJSON(v[k])
			if err != nil {
				return "", err
			}
			parts = append(parts, jsonString(k)+":"+raw)
		}
		return "{" + join(parts) + "}", nil
	default:
		return "", fmt.Errorf("acquisition: unsupported canonical value %T", value)
	}
}

func join(parts []string) string {
	out := ""
	for i, part := range parts {
		if i > 0 {
			out += ","
		}
		out += part
	}
	return out
}

// requestHash hashes the request object after removing request_sha256, the
// same rule the downloader protocol enforces.
func requestHash(object map[string]any) (string, error) {
	clone := make(map[string]any, len(object))
	for k, v := range object {
		if k == "request_sha256" {
			continue
		}
		clone[k] = v
	}
	raw, err := canonicalJSON(clone)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:]), nil
}

// jsonString mirrors JSON.stringify for strings: quote, backslash and control
// escapes only, with no HTML escaping and no U+2028/U+2029 rewrite. The
// maintained downloader uses the JavaScript rule, so encoding/json would
// produce a different request hash for titles containing &, <, > or those
// separators.
func jsonString(value string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range value {
		switch r {
		case '"':
			b.WriteString("\\\"")
		case '\\':
			b.WriteString("\\\\")
		case '\b':
			b.WriteString("\\b")
		case '\f':
			b.WriteString("\\f")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		default:
			if r < 0x20 {
				b.WriteString(fmt.Sprintf("\\u%04x", r))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
