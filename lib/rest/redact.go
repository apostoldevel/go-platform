package rest

import (
	"encoding/json"
	"strings"
)

// Redact is a JSON body as api.log_request should keep it: every value whose
// key is one of keys replaced by "***", the other keys left. Keys are compared
// without regard to case, as encoding/json matches them when it decodes the
// body — a key spelled "OLD" is read as "old" by the handler, so it is hidden
// as well. A body that is empty or not an object is not kept (nil).
func Redact(raw []byte, keys ...string) []byte {
	if len(raw) == 0 {
		return nil
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	for k := range m {
		for _, hide := range keys {
			if strings.EqualFold(k, hide) {
				m[k] = json.RawMessage(`"***"`)
				break
			}
		}
	}
	out, _ := json.Marshal(m)
	return out
}
