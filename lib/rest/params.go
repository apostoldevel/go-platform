package rest

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/apostoldevel/go-platform/lib/query"
)

// Handle registers a non-list route with its accepted query parameter names.
// Names outside the reserved namespace are left to the handler.
func Handle(mux *http.ServeMux, pattern string, h http.HandlerFunc, names ...string) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		for k := range r.URL.Query() {
			if query.Reserved(k) && !slices.Contains(names, k) {
				Fail(w, r, nil, problem.New(400, "validation", "Bad request", "unknown parameter "+k).WithCode(problem.CodeJSONKey))
				return
			}
		}
		h(w, r)
	})
}

// HandleEmpty registers a route accepting no body or an empty object.
func HandleEmpty(mux *http.ServeMux, pattern string, h http.HandlerFunc, names ...string) {
	Handle(mux, pattern, func(w http.ResponseWriter, r *http.Request) {
		if err := EmptyBody(r); err != nil {
			Fail(w, r, nil, err)
			return
		}
		h(w, r)
	}, names...)
}

// EmptyBody checks a parameterless action.
func EmptyBody(r *http.Request) error {
	_, fields, err := ActionBody(r)
	if err != nil {
		return err
	}
	return ActionKeys(nil).Check("", "", fields)
}

// ActionKeys lists exact external parameter names by entity and action code.
// An absent entry accepts no keys.
type ActionKeys map[string]map[string][]string

// Check validates the top-level keys after the visibility check.
func (a ActionKeys) Check(entity, action string, fields map[string]json.RawMessage) error {
	for k := range fields {
		if !slices.Contains(a[entity][action], k) {
			return problem.New(400, "validation", "Bad request", "unknown field "+k).WithCode(problem.CodeJSONKey)
		}
	}
	return nil
}

// ActionBody preserves the distinction between absent parameters and {}.
func ActionBody(r *http.Request) (json.RawMessage, map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	raw, err := ReadBody(r, &fields)
	if err == nil && len(raw) > 0 && fields == nil {
		err = problem.New(400, "validation", "Bad request", "body must be a JSON object or empty")
	}
	return raw, fields, err
}
