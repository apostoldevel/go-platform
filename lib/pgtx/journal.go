package pgtx

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
)

// journalPayload prepares the body shared by the request journal entry points.
// Route-specific fields are prepared by the handler before it sets Payload.
func (req *Request) journalPayload() any {
	if len(req.Payload) == 0 {
		return nil
	}

	dec := json.NewDecoder(bytes.NewReader(req.Payload))
	dec.UseNumber()
	var body any
	if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF {
		return req.Payload // retain the database's JSON validation
	}
	if !redactJournalFields(body) {
		return req.Payload
	}
	out, err := json.Marshal(body)
	if err != nil {
		return nil
	}
	return out
}

func redactJournalFields(value any) (changed bool) {
	switch fields := value.(type) {
	case map[string]any:
		var hasTicket bool
		for key := range fields {
			if strings.EqualFold(key, "ticket") {
				hasTicket = true
				break
			}
		}
		for key, field := range fields {
			_, isString := field.(string)
			if journalCredential(key) ||
				(hasTicket && strings.EqualFold(key, "code")) ||
				(isString && strings.EqualFold(key, "session")) {
				fields[key] = "***"
				changed = true
			} else if redactJournalFields(field) {
				changed = true
			}
		}
	case []any:
		for _, item := range fields {
			if redactJournalFields(item) {
				changed = true
			}
		}
	}
	return changed
}

func journalCredential(key string) bool {
	for _, name := range [...]string{
		"password", "oldpass", "newpass", "hidden", "pin", "new_pin",
		"token", "access_token", "refresh_token", "id_token",
		"secret", "client_secret", "api_key", "private_key",
		"ticket", "securityanswer", "verification_code", "authorization_code",
	} {
		if strings.EqualFold(key, name) {
			return true
		}
	}
	return false
}
