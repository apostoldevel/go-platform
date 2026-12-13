package notice

import (
	"encoding/json"

	"github.com/apostoldevel/go-platform/lib/openapi"
)

// Row is a row of the view api.notice: one notice addressed to the caller. The
// columns of the object are null where the notice names no object or the
// database does not show it.
type Row struct {
	ID              string          `json:"id" format:"uuid" doc:"Identifier of the notice."`
	UserID          string          `json:"userid" format:"uuid" doc:"The recipient: the caller."`
	Object          *string         `json:"object" format:"uuid" doc:"The object the notice is about, or null."`
	Entity          *string         `json:"entity" format:"uuid" doc:"Entity of the object."`
	EntityCode      *string         `json:"entitycode" doc:"Code of the entity."`
	EntityName      *string         `json:"entityname" doc:"Name of the entity."`
	Class           *string         `json:"class" format:"uuid" doc:"Class of the object."`
	ClassCode       *string         `json:"classcode" doc:"Code of the class."`
	ClassLabel      *string         `json:"classlabel" doc:"Label of the class."`
	Type            *string         `json:"type" format:"uuid" doc:"Type of the object."`
	TypeCode        *string         `json:"typecode" doc:"Code of the type."`
	TypeName        *string         `json:"typename" doc:"Name of the type."`
	TypeDescription *string         `json:"typedescription" doc:"Description of the type."`
	Label           *string         `json:"label" doc:"Label of the object."`
	Text            string          `json:"text" doc:"Text of the notice."`
	Category        string          `json:"category" doc:"Category tag."`
	Status          int32           `json:"status" doc:"Delivery status: 0 created, 1 delivered, 2 read, 3 accepted, 4 refused."`
	StatusCode      string          `json:"statuscode" doc:"The status as a code: created, delivered, read, accepted, refused."`
	Created         string          `json:"created" format:"date-time" doc:"Time the notice was created, as an ISO 8601 timestamp with a UTC offset."`
	Updated         string          `json:"updated" format:"date-time" doc:"Time of the last edit of the notice, as an ISO 8601 timestamp with a UTC offset. Marking the notice read leaves this time unchanged."`
	Data            json.RawMessage `json:"data" doc:"Free JSON attached to the notice, or null."`
}

// Marked is the answer of the two mark actions.
type Marked struct {
	Marked bool `json:"marked" doc:"True when at least one notice became read."`
}

// Operations is the module's description of its routes.
func (m *module) Operations() []openapi.Operation { return openapi.Docs(m.docs()...) }

var _ openapi.Documented = (*module)(nil)

func (m *module) docs() []openapi.Doc {
	p := notices.Prefix
	row := openapi.Schema{Name: "Notice", Value: Row{}, Mode: openapi.Row,
		Description: "A row of api.notice: a notice addressed to the caller."}
	marked := openapi.Schema{Name: "NoticeMarked", Value: Marked{}, Mode: openapi.Row,
		Description: "The answer of a mark action (api.mark_notice)."}
	return []openapi.Doc{
		{Method: "GET", Path: p, ID: "notices_list", Tag: "notices",
			Summary:     "List the caller's notices",
			Description: "The notices addressed to the caller, filtered, sorted and paged (api.list_notice and api.count_notice); nobody's notices but the caller's, an administrator's included. total counts the rows of the same selection before paging. Without sort the order is not defined: ask for sort=-created to page from the newest.",
			Params:      openapi.ListParams(),
			OK:          openapi.OK200("The page.", openapi.Page(row)),
			Bad:         "A bad filter, sort, fields or page value, or a query parameter the list does not know."},
		{Method: "POST", Path: p + "/{id}/actions/mark", ID: "notices_mark", Tag: "notices",
			Summary:     "Mark a notice read",
			Description: "Sets the status of one notice of the caller to read (api.mark_notice). A notice that is read, accepted or refused already, one of another user and one that does not exist are left as they are and answer marked false; they are not told apart. The request has no body; one with any key is refused.",
			Params:      []openapi.Param{openapi.PathID("id", "Identifier of the notice.")},
			OK:          openapi.OK200("Whether the notice changed.", marked),
			Bad:         "The id is not a UUID, or the request has a body that is not empty."},
		{Method: "POST", Path: p + "/actions/mark-all", ID: "notices_mark_all", Tag: "notices",
			Summary:     "Mark every notice read",
			Description: "Sets every unread notice of the caller to read (api.mark_notice with a null id). The request has no body; one with any key is refused, an id among them: one notice is marked by its own path.",
			OK:          openapi.OK200("Whether any notice changed.", marked),
			Bad:         "The request has a body that is not empty."},
	}
}
