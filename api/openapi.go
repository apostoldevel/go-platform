package api

import (
	"encoding/json"

	"github.com/apostoldevel/go-platform/lib/numeric"
	"github.com/apostoldevel/go-platform/lib/openapi"
)

// Row is one entry of the API journal: a request the service took.
type Row struct {
	ID        int64           `json:"id" doc:"Identifier of the entry."`
	Datetime  string          `json:"datetime" format:"date-time" doc:"Time the request was recorded."`
	Su        string          `json:"su" doc:"Database login the request was recorded under."`
	Session   *string         `json:"session" doc:"A one-way digest of the session code, not the code: entries of one session share it, and it cannot be presented as a session."`
	Username  *string         `json:"username" doc:"Login of the user, or null."`
	Path      string          `json:"path" doc:"Path of the request."`
	JSON      json.RawMessage `json:"json" doc:"The payload as the request log keeps it; null when there is none. The service adds a _request member to what it records: method, status and, when known, the request id and the error code."`
	Nonce     *float64        `json:"nonce" doc:"Nonce of a signed request, microseconds since the epoch, or null."`
	NonceTime *string         `json:"noncetime" format:"date-time" doc:"The nonce as a time, or null."`
	Signature *string         `json:"signature" doc:"Signature of a signed request, or null."`
	Runtime   *numeric.Value  `json:"runtime" doc:"Seconds part of the time the request took, to milliseconds, or null."`
	EventID   *int64          `json:"eventid" doc:"Identifier of the event log entry linked to the request, or null."`
	Error     *string         `json:"error" doc:"Always null."`
}

// Operations is the module's description of its routes.
func (m *module) Operations() []openapi.Operation { return openapi.Docs(m.docs()...) }

var _ openapi.Documented = (*module)(nil)

// listParams are openapi.ListParams with `fields` said as this list treats it.
func listParams() []openapi.Param {
	ps := openapi.ListParams()
	for i := range ps {
		if ps[i].Name == "fields" {
			ps[i].Description = "Comma-separated properties to return; the others are left out of each item. A name the row does not have is ignored."
		}
	}
	return ps
}

func (m *module) docs() []openapi.Doc {
	p := apiLog.Prefix
	row := openapi.Schema{Name: "ApiLog", Value: Row{}, Mode: openapi.Row,
		Description: "An entry of the API journal. Every property is present, a property that has no value is null. In a list answered with `fields`, only the named properties are present."}
	etag := openapi.Header{Name: "ETag", Description: "Weak ETag of the row: a digest of it.", Schema: openapi.String}
	const admin = " Administrators only."
	return []openapi.Doc{
		{Method: "GET", Path: p, ID: "api_log_list", Tag: "api-log", Administrative: true,
			Summary:     "List the API journal",
			Description: "The requests the service has recorded, filtered, sorted and paged. total counts the rows of the same selection before paging." + admin,
			Params:      listParams(),
			OK:          openapi.OK200("The page.", openapi.Page(row)),
			Bad:         "A bad filter, sort, fields or page value, or a query parameter the list does not know."},
		{Method: "GET", Path: p + "/{id}", ID: "api_log_get", Tag: "api-log", Administrative: true,
			Summary:     "Get an entry of the API journal",
			Description: "One entry. The answer carries an ETag and honours If-None-Match." + admin,
			Params: []openapi.Param{openapi.PathInt("id", "Identifier of the entry."), {Name: "If-None-Match", In: "header", Schema: openapi.String,
				Description: "The ETag of the copy the client holds: when it is current the answer is 304 with no body."}},
			OK:       []openapi.Response{{Status: "200", Description: "The entry.", Schema: row, Headers: []openapi.Header{etag}}},
			Bad:      "The id is not a positive integer.",
			NotFound: "There is no such entry.",
			Extra:    []openapi.Response{{Status: "304", Description: "The entry has not changed since If-None-Match. No body.", Headers: []openapi.Header{etag}}}},
	}
}
