package report

import (
	"encoding/json"

	"github.com/apostoldevel/go-platform/lib/openapi"
)

// TreeRow is a row of api.report_tree: a node of the tree the reports hang
// on. A column is a pointer where the view can give NULL: the texts of a LEFT
// JOIN on the session's locale and the columns the table leaves nullable.
type TreeRow struct {
	ID               string  `json:"id" format:"uuid" doc:"Identifier of the node (the same as its object)."`
	Object           string  `json:"object" format:"uuid" doc:"Identifier of the underlying object."`
	Parent           *string `json:"parent" format:"uuid" doc:"Parent object, or null."`
	Entity           string  `json:"entity" format:"uuid" doc:"Entity of the object."`
	EntityCode       string  `json:"entitycode" doc:"Code of the entity."`
	EntityName       *string `json:"entityname" doc:"Name of the entity in the session's locale, or null."`
	Class            string  `json:"class" format:"uuid" doc:"Class of the object."`
	ClassCode        string  `json:"classcode" doc:"Code of the class."`
	ClassLabel       *string `json:"classlabel" doc:"Label of the class in the session's locale, or null."`
	Type             string  `json:"type" format:"uuid" doc:"Type of the object."`
	TypeCode         string  `json:"typecode" doc:"Code of the type."`
	TypeName         *string `json:"typename" doc:"Name of the type in the session's locale, or null."`
	TypeDescription  *string `json:"typedescription" doc:"Description of the type in the session's locale, or null."`
	Root             string  `json:"root" format:"uuid" doc:"The root node of the tree."`
	Node             *string `json:"node" format:"uuid" doc:"The node above this one, or null at the top."`
	Level            int32   `json:"level" doc:"Depth of the node in the tree."`
	Sequence         int32   `json:"sequence" doc:"Position of the node among its siblings."`
	Code             string  `json:"code" doc:"Code of the node."`
	Name             *string `json:"name" doc:"Name of the node in the session's locale, or null."`
	Label            *string `json:"label" doc:"Label of the object in the session's locale, or null."`
	Description      *string `json:"description" doc:"Description of the node in the session's locale, or null."`
	StateType        string  `json:"statetype" format:"uuid" doc:"Type of the state: created, enabled, disabled, deleted."`
	StateTypeCode    string  `json:"statetypecode" doc:"Code of the state type."`
	StateTypeName    *string `json:"statetypename" doc:"Name of the state type in the session's locale, or null."`
	State            string  `json:"state" format:"uuid" doc:"Current state of the workflow."`
	StateCode        string  `json:"statecode" doc:"Code of the current state."`
	StateLabel       *string `json:"statelabel" doc:"Label of the current state in the session's locale, or null."`
	LastUpdate       string  `json:"lastupdate" format:"date-time" doc:"Time of the last update."`
	Owner            string  `json:"owner" format:"uuid" doc:"User that owns the object."`
	OwnerCode        string  `json:"ownercode" doc:"Login of the owner."`
	OwnerName        string  `json:"ownername" doc:"Name of the owner."`
	Created          string  `json:"created" format:"date-time" doc:"Time of creation."`
	Oper             string  `json:"oper" format:"uuid" doc:"User that made the last operation."`
	OperCode         string  `json:"opercode" doc:"Login of that user."`
	OperName         string  `json:"opername" doc:"Name of that user."`
	OperDate         string  `json:"operdate" format:"date-time" doc:"Operating date of the last operation."`
	Scope            string  `json:"scope" format:"uuid" doc:"Scope (the database's visibility boundary) the object lives in."`
	ScopeCode        string  `json:"scopecode" doc:"Code of the scope."`
	ScopeName        string  `json:"scopename" doc:"Name of the scope."`
	ScopeDescription *string `json:"scopedescription" doc:"Description of the scope, or null."`
}

// Row is a row of api.report: a report definition — the node it hangs on,
// the form it asks for and the class it is bound to.
type Row struct {
	ID               string          `json:"id" format:"uuid" doc:"Identifier of the report (the same as its object)."`
	Object           string          `json:"object" format:"uuid" doc:"Identifier of the underlying object."`
	Parent           *string         `json:"parent" format:"uuid" doc:"Parent object, or null."`
	Entity           string          `json:"entity" format:"uuid" doc:"Entity of the object."`
	EntityCode       string          `json:"entitycode" doc:"Code of the entity."`
	EntityName       *string         `json:"entityname" doc:"Name of the entity in the session's locale, or null."`
	Class            string          `json:"class" format:"uuid" doc:"Class of the object."`
	ClassCode        string          `json:"classcode" doc:"Code of the class."`
	ClassLabel       *string         `json:"classlabel" doc:"Label of the class in the session's locale, or null."`
	Type             string          `json:"type" format:"uuid" doc:"Type of the object."`
	TypeCode         string          `json:"typecode" doc:"Code of the type."`
	TypeName         *string         `json:"typename" doc:"Name of the type in the session's locale, or null."`
	TypeDescription  *string         `json:"typedescription" doc:"Description of the type in the session's locale, or null."`
	Tree             string          `json:"tree" format:"uuid" doc:"The node of the tree the report hangs on."`
	TreeCode         string          `json:"treecode" doc:"Code of the node."`
	TreeName         *string         `json:"treename" doc:"Name of the node in the session's locale, or null."`
	TreeDescription  *string         `json:"treedescription" doc:"Description of the node in the session's locale, or null."`
	Form             string          `json:"form" format:"uuid" doc:"The form the report asks for before a build."`
	FormCode         string          `json:"formcode" doc:"Code of the form."`
	FormName         *string         `json:"formname" doc:"Name of the form in the session's locale, or null."`
	FormDescription  *string         `json:"formdescription" doc:"Description of the form in the session's locale, or null."`
	Binding          *string         `json:"binding" format:"uuid" doc:"The class the report is bound to, or null."`
	BindingCode      *string         `json:"bindingcode" doc:"Code of that class, or null."`
	BindingLabel     *string         `json:"bindinglabel" doc:"Label of that class in the session's locale, or null."`
	Code             string          `json:"code" doc:"Code of the report."`
	Name             *string         `json:"name" doc:"Name of the report in the session's locale, or null."`
	Label            *string         `json:"label" doc:"Label of the object in the session's locale, or null."`
	Description      *string         `json:"description" doc:"Description of the report in the session's locale, or null."`
	Info             json.RawMessage `json:"info" doc:"Free JSON the definition carries, or null."`
	StateType        string          `json:"statetype" format:"uuid" doc:"Type of the state: created, enabled, disabled, deleted."`
	StateTypeCode    string          `json:"statetypecode" doc:"Code of the state type."`
	StateTypeName    *string         `json:"statetypename" doc:"Name of the state type in the session's locale, or null."`
	State            string          `json:"state" format:"uuid" doc:"Current state of the workflow."`
	StateCode        string          `json:"statecode" doc:"Code of the current state."`
	StateLabel       *string         `json:"statelabel" doc:"Label of the current state in the session's locale, or null."`
	LastUpdate       string          `json:"lastupdate" format:"date-time" doc:"Time of the last update."`
	Owner            string          `json:"owner" format:"uuid" doc:"User that owns the object."`
	OwnerCode        string          `json:"ownercode" doc:"Login of the owner."`
	OwnerName        string          `json:"ownername" doc:"Name of the owner."`
	Created          string          `json:"created" format:"date-time" doc:"Time of creation."`
	Oper             string          `json:"oper" format:"uuid" doc:"User that made the last operation."`
	OperCode         string          `json:"opercode" doc:"Login of that user."`
	OperName         string          `json:"opername" doc:"Name of that user."`
	OperDate         string          `json:"operdate" format:"date-time" doc:"Operating date of the last operation."`
	Scope            string          `json:"scope" format:"uuid" doc:"Scope (the database's visibility boundary) the object lives in."`
	ScopeCode        string          `json:"scopecode" doc:"Code of the scope."`
	ScopeName        string          `json:"scopename" doc:"Name of the scope."`
	ScopeDescription *string         `json:"scopedescription" doc:"Description of the scope, or null."`
}

// ReadyRow is a row of api.report_ready: one run of a report — the form it
// was built with and the state of the build. Its files are the object's.
type ReadyRow struct {
	ID                string          `json:"id" format:"uuid" doc:"Identifier of the run (the same as its object)."`
	Object            string          `json:"object" format:"uuid" doc:"Identifier of the underlying object."`
	Parent            *string         `json:"parent" format:"uuid" doc:"Parent object, or null."`
	Entity            string          `json:"entity" format:"uuid" doc:"Entity of the object."`
	EntityCode        string          `json:"entitycode" doc:"Code of the entity."`
	EntityName        *string         `json:"entityname" doc:"Name of the entity in the session's locale, or null."`
	Class             string          `json:"class" format:"uuid" doc:"Class of the object."`
	ClassCode         string          `json:"classcode" doc:"Code of the class."`
	ClassLabel        *string         `json:"classlabel" doc:"Label of the class in the session's locale, or null."`
	Type              string          `json:"type" format:"uuid" doc:"Type of the run."`
	TypeCode          string          `json:"typecode" doc:"Code of the type."`
	TypeName          *string         `json:"typename" doc:"Name of the type in the session's locale, or null."`
	TypeDescription   *string         `json:"typedescription" doc:"Description of the type in the session's locale, or null."`
	Report            string          `json:"report" format:"uuid" doc:"The report this is a run of."`
	ReportCode        string          `json:"reportcode" doc:"Code of the report."`
	ReportName        *string         `json:"reportname" doc:"Name of the report in the session's locale, or null."`
	ReportDescription *string         `json:"reportdescription" doc:"Description of the report in the session's locale, or null."`
	Form              json.RawMessage `json:"form" doc:"The filled form the run was built with, or null."`
	Label             *string         `json:"label" doc:"Label of the object in the session's locale, or null."`
	Description       *string         `json:"description" doc:"Description of the run in the session's locale, or null."`
	StateType         string          `json:"statetype" format:"uuid" doc:"Type of the state: created, enabled, disabled, deleted."`
	StateTypeCode     string          `json:"statetypecode" doc:"Code of the state type."`
	StateTypeName     *string         `json:"statetypename" doc:"Name of the state type in the session's locale, or null."`
	State             string          `json:"state" format:"uuid" doc:"Current state of the run."`
	StateCode         string          `json:"statecode" doc:"Code of the current state: progress while the report server builds it, then the state the build ends in."`
	StateLabel        *string         `json:"statelabel" doc:"Label of the current state in the session's locale, or null."`
	LastUpdate        string          `json:"lastupdate" format:"date-time" doc:"Time of the last update."`
	Owner             string          `json:"owner" format:"uuid" doc:"User that owns the run: who built it."`
	OwnerCode         string          `json:"ownercode" doc:"Login of the owner."`
	OwnerName         string          `json:"ownername" doc:"Name of the owner."`
	Created           string          `json:"created" format:"date-time" doc:"Time of creation."`
	Oper              string          `json:"oper" format:"uuid" doc:"User that made the last operation."`
	OperCode          string          `json:"opercode" doc:"Login of that user."`
	OperName          string          `json:"opername" doc:"Name of that user."`
	OperDate          string          `json:"operdate" format:"date-time" doc:"Operating date of the last operation."`
	Area              string          `json:"area" format:"uuid" doc:"Area of the run."`
	AreaCode          string          `json:"areacode" doc:"Code of the area."`
	AreaName          string          `json:"areaname" doc:"Name of the area."`
	AreaDescription   *string         `json:"areadescription" doc:"Description of the area, or null."`
	Scope             string          `json:"scope" format:"uuid" doc:"Scope (the database's visibility boundary) the object lives in."`
	ScopeCode         string          `json:"scopecode" doc:"Code of the scope."`
	ScopeName         string          `json:"scopename" doc:"Name of the scope."`
	ScopeDescription  *string         `json:"scopedescription" doc:"Description of the scope, or null."`
}

// Operations is the module's description of its routes.
func (m *module) Operations() []openapi.Operation { return openapi.Docs(m.docs()...) }

var _ openapi.Documented = (*module)(nil)

func (m *module) docs() []openapi.Doc {
	tree := openapi.Schema{Name: "ReportTreeNode", Value: TreeRow{}, Mode: openapi.Row,
		Description: "A row of api.report_tree: a node of the tree the reports hang on."}
	report := openapi.Schema{Name: "Report", Value: Row{}, Mode: openapi.Row,
		Description: "A row of api.report: a report definition."}
	run := openapi.Schema{Name: "ReportRun", Value: ReadyRow{}, Mode: openapi.Row,
		Description: "A row of api.report_ready: one run of a report."}
	formBody := openapi.Schema{Name: "ReportFormBuild", Value: FormBody{}, Mode: openapi.Create,
		Description: "The parameters of a form build."}
	buildBody := openapi.Schema{Name: "ReportBuild", Value: BuildBody{}, Mode: openapi.Create,
		Description: "The filled form of a build."}
	etag := openapi.Header{Name: "ETag", Description: "Weak ETag of the row: a digest of it.", Schema: openapi.String}
	reportID := openapi.PathID("id", "Identifier of the report.")
	const access = " Only what the caller may read is listed: the database filters by the caller's access, an administrator's included."
	const build = " The database decides whether the caller may build the report: an administrator may; anyone else only where the registry allows a reader of the report and its form to build it. A refusal is the database's (ERR-400-001)."
	return []openapi.Doc{
		{Method: "GET", Path: Prefix + "/tree", ID: "reports_tree", Tag: "reports",
			Summary:     "List the tree of reports",
			Description: "The nodes of the tree the reports hang on (api.list_report_tree), all of them in one array: the tree is a catalogue, not paged." + access + " Takes no query parameters.",
			OK:          openapi.OK200("The nodes.", openapi.Array(tree)),
			Bad:         "A query parameter: the list takes none."},
		{Method: "GET", Path: Prefix, ID: "reports_list", Tag: "reports",
			Summary:     "List the reports",
			Description: "The report definitions (api.list_report), all of them in one array: a catalogue, not paged." + access + " Takes no query parameters.",
			OK:          openapi.OK200("The reports.", openapi.Array(report)),
			Bad:         "A query parameter: the list takes none."},
		{Method: "POST", Path: Prefix + "/{id}/actions/build-form", ID: "reports_build_form", Tag: "reports",
			Summary:     "Build the form of a report",
			Description: "Runs the function of the report's form with the parameters and answers the JSON it returns, as it is (api.build_report_form). The id names the report or its form. Writes nothing." + build + " The refusal comes before the id is looked up, so it tells nothing about the id; for a caller allowed to build, an id that is neither a report nor a form is the catalogue's NotFound.",
			Params:      []openapi.Param{openapi.PathID("id", "Identifier of the report, or of its form.")},
			Body:        &openapi.Body{Description: "Optional; with no body the function gets no parameters.", Schema: formBody},
			OK:          openapi.OK200("The form, as the form's function builds it.", map[string]any{}),
			Bad:         "The id is not a UUID, the body is not a JSON object, a key other than params, or params that is not an object; or the database refused the build (ERR-400-001).",
			Extra:       []openapi.Response{{Status: "413", Problem: true, Description: "The body is over 1 MiB."}},
		},
		{Method: "POST", Path: Prefix + "/{id}/actions/build", ID: "reports_build", Tag: "reports",
			Summary:     "Build a report",
			Description: "Creates a run of the report with the filled form (api.build_report). The run is answered at once, in the state progress; the report server builds it afterwards. Poll the Location (GET /reports/ready/{id}, with If-None-Match) until the state changes; the result is the run's files, GET /objects/{id}/files. A run larger than 1 MiB is answered with form null; the run at Location carries it." + build + " One request is one transaction.",
			Params: []openapi.Param{reportID, {Name: "Idempotency-Key", In: "header", Schema: openapi.String,
				Description: openapi.IdempotencyKeyDescription}},
			Body: &openapi.Body{Description: "Optional; with no body the run gets no form.", Schema: buildBody},
			OK: []openapi.Response{{Status: "201", Description: "The run.", Schema: run, Headers: []openapi.Header{
				{Name: "Location", Description: "Path of the run.", Schema: openapi.String}}}},
			Bad: "The id is not a UUID, the body is not a JSON object, a key other than form, or form that is not an object; or the database refused the build (ERR-400-001).",
			Extra: []openapi.Response{{Status: "409", Problem: true, Description: "Idempotency-Key reused with a different body, or its first request is still in progress."},
				{Status: "413", Problem: true, Description: "The body is over 8 MiB."}}},
		{Method: "GET", Path: ready.Prefix, ID: "reports_ready_list", Tag: "reports",
			Summary:     "List the runs of reports",
			Description: "The runs, filtered, sorted and paged (api.list_report_ready and api.count_report_ready); total counts the rows of the same selection before paging." + access + " Without sort the order is not defined: ask for sort=-created to page from the newest.",
			Params:      openapi.ListParams(),
			OK:          openapi.OK200("The page.", openapi.Page(run)),
			Bad:         "A bad filter, sort, fields or page value, or a query parameter the list does not know."},
		{Method: "GET", Path: ready.Prefix + "/{id}", ID: "reports_ready_get", Tag: "reports",
			Summary:     "Get a run of a report",
			Description: "One run (api.get_report_ready), to follow its state after a build. The answer carries an ETag and honours If-None-Match, so polling costs no body while nothing changes.",
			Params: []openapi.Param{openapi.PathID("id", "Identifier of the run."), {Name: "If-None-Match", In: "header", Schema: openapi.String,
				Description: "The ETag of the copy the client holds: when it is current the answer is 304 with no body."}},
			OK:       []openapi.Response{{Status: "200", Description: "The run.", Schema: run, Headers: []openapi.Header{etag}}},
			Bad:      "The id is not a UUID.",
			NotFound: "There is no such run, or the caller may not read it; the two are not told apart.",
			Extra:    []openapi.Response{{Status: "304", Description: "The run has not changed since If-None-Match. No body.", Headers: []openapi.Header{etag}}}},
	}
}
