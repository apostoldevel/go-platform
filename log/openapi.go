package log

import (
	"github.com/apostoldevel/go-platform/lib/openapi"
)

// UserLogRow is one entry of the event log, as the database shows it to the
// caller: the row of both /me/event-log and /event-log. Every column but the id is a pointer
// (nullable): a view does not say which can be NULL.
type UserLogRow struct {
	ID        int64   `json:"id" doc:"Identifier of the entry."`
	Type      *string `json:"type" doc:"Type of the entry: M message, W warning, E error, D debug." enum:"M,W,E,D"`
	TypeName  *string `json:"typename" doc:"Name of the type."`
	Datetime  *string `json:"datetime" format:"date-time" doc:"Operating time of the entry."`
	Timestamp *string `json:"timestamp" format:"date-time" doc:"Time the entry was written."`
	Username  *string `json:"username" doc:"Login of the user the entry was written for."`
	Session   *string `json:"session" doc:"Code of the session the entry was written in; null where the database withholds it (a configuration may give no session code in a journal)."`
	Code      *int32  `json:"code" doc:"Numeric code of the event."`
	Scope     *string `json:"scope" doc:"Area of the system the event belongs to."`
	Event     *string `json:"event" doc:"Name of the event."`
	Text      *string `json:"text" doc:"Text of the entry."`
	Category  *string `json:"category" doc:"Category of the entry."`
	Object    *string `json:"object" format:"uuid" doc:"The object the entry is about, or null."`
}

// Input is the body of POST /event-log.
type Input struct {
	Type  string  `json:"type" required:"create" enum:"M,W,E,D" doc:"Type of the entry: M message, W warning, E error, D debug."`
	Code  *int    `json:"code" required:"create" doc:"Numeric code of the event. An entry without it is refused."`
	Scope *string `json:"scope" doc:"Area of the system the event belongs to; api when absent."`
	Text  string  `json:"text" required:"create" doc:"Text of the entry."`
}

// Operations is the module's description of its routes: the caller's own
// journal and the whole log, which is the administrators'.
func (m *module) Operations() []openapi.Operation { return openapi.Docs(m.docs()...) }

var _ openapi.Documented = (*module)(nil)

// listParams are openapi.ListParams with `fields` said as these lists treat it.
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
	mine, all := myLog.Prefix, eventLog.Prefix
	const rowDoc = " Every property is present, a property that has no value is null. In a list answered with `fields`, only the named properties are present."
	row := openapi.Schema{Name: "UserLog", Value: UserLogRow{}, Mode: openapi.Row,
		Description: "An entry of the event log as the caller's own journal answers it." + rowDoc}
	entryRow := openapi.Schema{Name: "EventLog", Value: UserLogRow{}, Mode: openapi.Row,
		Description: "An entry of the event log." + rowDoc}
	in := openapi.Schema{Name: "EventLogInput", Value: Input{}, Mode: openapi.Create,
		Description: "Body of POST " + all + ". A key the schema does not name is refused with 400."}
	etag := openapi.Header{Name: "ETag", Description: "Weak ETag of the row: a digest of it.", Schema: openapi.String}
	id := openapi.PathInt("id", "Identifier of the entry.")
	inm := openapi.Param{Name: "If-None-Match", In: "header", Schema: openapi.String,
		Description: "The ETag of the copy the client holds: when it is current the answer is 304 with no body."}
	unchanged := []openapi.Response{{Status: "304", Description: "The entry has not changed since If-None-Match. No body.", Headers: []openapi.Header{etag}}}
	const (
		badList = "A bad filter, sort, fields or page value, or a query parameter the list does not know."
		badID   = "The id is not a positive integer."
		seen    = " Only the entries written for the caller are answered here, to an administrator too."
		total   = " total counts the rows of the same selection before paging."
		admin   = " Administrators only."
	)
	return []openapi.Doc{
		{Method: "GET", Path: mine, ID: "me_event_log_list", Tag: "me",
			Summary:     "List the caller's event log",
			Description: "The entries of the event log written for the caller, filtered, sorted and paged." + total + seen,
			Params:      listParams(),
			OK:          openapi.OK200("The page.", openapi.Page(row)),
			Bad:         badList},
		{Method: "GET", Path: mine + "/{id}", ID: "me_event_log_get", Tag: "me",
			Summary:     "Get an entry of the caller's event log",
			Description: "One entry." + seen + " The answer carries an ETag and honours If-None-Match.",
			Params:      []openapi.Param{id, inm},
			OK:          []openapi.Response{{Status: "200", Description: "The entry.", Schema: row, Headers: []openapi.Header{etag}}},
			Bad:         badID,
			NotFound:    "There is no such entry, or the database does not show it to the caller; the two are not told apart.",
			Extra:       unchanged},
		{Method: "GET", Path: all, ID: "event_log_list", Tag: "event-log", Administrative: true,
			Summary:     "List the event log",
			Description: "The entries of the whole event log, filtered, sorted and paged." + total + admin,
			Params:      listParams(),
			OK:          openapi.OK200("The page.", openapi.Page(entryRow)),
			Bad:         badList},
		{Method: "GET", Path: all + "/{id}", ID: "event_log_get", Tag: "event-log", Administrative: true,
			Summary:     "Get an entry of the event log",
			Description: "One entry. The answer carries an ETag and honours If-None-Match." + admin,
			Params:      []openapi.Param{id, inm},
			OK:          []openapi.Response{{Status: "200", Description: "The entry.", Schema: entryRow, Headers: []openapi.Header{etag}}},
			Bad:         badID,
			NotFound:    "There is no such entry.",
			Extra:       unchanged},
		{Method: "POST", Path: all, ID: "event_log_create", Tag: "event-log", Administrative: true,
			Summary:     "Write an entry to the event log",
			Description: "Adds one entry, written for the caller; the answer is the new entry. Entries are not changed or deleted through the API." + admin,
			Params: []openapi.Param{{Name: "Idempotency-Key", In: "header", Schema: openapi.String,
				Description: openapi.IdempotencyKeyDescription}},
			Body: &openapi.Body{Required: true, Schema: in},
			OK: []openapi.Response{{Status: "201", Description: "Written.", Schema: entryRow, Headers: []openapi.Header{
				{Name: "Location", Description: "Path of the new entry.", Schema: openapi.String}}}},
			Bad: "No body, an unknown key, a value of the wrong type, a type other than M, W, E or D, a missing or empty text, or a missing code.",
			Extra: []openapi.Response{
				{Status: "409", Problem: true, Description: "Idempotency-Key reused with a different body, or a request with it is still in progress."},
				{Status: "413", Problem: true, Description: "The body is over 1 MiB."}}},
	}
}
