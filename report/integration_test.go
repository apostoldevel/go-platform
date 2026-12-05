//go:build integration

package report

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/internal/resttest"
	"github.com/apostoldevel/go-platform/lib/pgtx"
)

func mod(d resttest.Doer) platform.Module { return New(Config{Doer: d}) }

// keysOf are the json names of a row struct.
func keysOf(row any) map[string]bool {
	out := map[string]bool{}
	for rt, i := reflect.TypeOf(row), 0; i < rt.NumField(); i++ {
		out[rt.Field(i).Tag.Get("json")] = true
	}
	return out
}

func idsOf(t *testing.T, body []byte) []string {
	t.Helper()
	var rows []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	sort.Strings(ids)
	return ids
}

// codeOf is the catalogue code of a problem answer.
func codeOf(body []byte) string {
	var p struct {
		Code *string `json:"code"`
	}
	if json.Unmarshal(body, &p) != nil || p.Code == nil {
		return ""
	}
	return *p.Code
}

// The administrator reads the two catalogues as the functions give them,
// builds the form and a run of a named report, and follows the run; another
// user, with the registry's default (no build by access), is refused both
// builds and does not see the administrator's run by id, in the list or in
// its total. The fixture is the platform report user_list, by its code.
func TestIntegration_Reports(t *testing.T) {
	l := resttest.Start(t, "go-report-test", mod)

	// the catalogues: arrays of exactly what the functions give the caller
	for path, fn := range map[string]string{"/api/v2/reports/tree": "list_report_tree", "/api/v2/reports": "list_report"} {
		rec := l.Call("GET", path, "")
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		got, want := idsOf(t, rec.Body.Bytes()), idsOf(t, l.Rows(t, fn, pgtx.Args{"limit": 0}))
		if len(got) == 0 || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: %v, %s gives %v", path, got, fn, want)
		}
	}
	var reports []map[string]json.RawMessage
	if err := json.Unmarshal(l.Call("GET", "/api/v2/reports", "").Body.Bytes(), &reports); err != nil {
		t.Fatal(err)
	}
	var report string
	for _, r := range reports {
		if string(r["code"]) == `"user_list"` {
			_ = json.Unmarshal(r["id"], &report)
		}
	}
	if report == "" {
		t.Fatal("no report user_list in the catalogue")
	}
	wire := map[string]bool{}
	for k := range reports[0] {
		wire[k] = true
	}
	if !reflect.DeepEqual(wire, keysOf(Row{})) {
		t.Fatalf("columns of a report %v, described %v", wire, keysOf(Row{}))
	}
	var tree []map[string]json.RawMessage
	_ = json.Unmarshal(l.Call("GET", "/api/v2/reports/tree", "").Body.Bytes(), &tree)
	wire = map[string]bool{}
	for k := range tree[0] {
		wire[k] = true
	}
	if !reflect.DeepEqual(wire, keysOf(TreeRow{})) {
		t.Fatalf("columns of a node %v, described %v", wire, keysOf(TreeRow{}))
	}

	// the form: what api.build_report_form answers for the same id and params
	form := l.Call("POST", "/api/v2/reports/"+report+"/actions/build-form", `{"params":{}}`)
	if want := l.Row(t, "build_report_form", pgtx.Args{"id": report, "params": json.RawMessage(`{}`)}); form.Code != 200 || !resttest.SameJSON(form.Body.Bytes(), want) {
		t.Fatalf("build-form: %d %s, the function gives %s", form.Code, form.Body, want)
	}

	// a build: 201, the run with the form as sent, its Location readable
	tag := fmt.Sprint(time.Now().UnixNano())
	body := `{"form":{"go_report_test":"` + tag + `"}}`
	built := l.Call("POST", "/api/v2/reports/"+report+"/actions/build", body, "Idempotency-Key", "go-report-"+tag)
	var run ReadyRow
	if built.Code != 201 || json.Unmarshal(built.Body.Bytes(), &run) != nil {
		t.Fatalf("build: %d %s", built.Code, built.Body)
	}
	if run.Report != report || !resttest.SameJSON(run.Form, []byte(`{"go_report_test":"`+tag+`"}`)) {
		t.Fatalf("the run is not of the report with the form: %s", built.Body)
	}
	loc := built.Header().Get("Location")
	if loc != "/api/v2/reports/ready/"+run.ID {
		t.Fatalf("Location %q for run %s", loc, run.ID)
	}
	again := l.Call("POST", "/api/v2/reports/"+report+"/actions/build", body, "Idempotency-Key", "go-report-"+tag)
	if again.Code != 201 || again.Header().Get("Idempotency-Replayed") != "true" || !strings.Contains(again.Body.String(), run.ID) {
		t.Fatalf("the same key built again: %d %s", again.Code, again.Body)
	}
	got := l.Call("GET", loc, "")
	if got.Code != 200 || !strings.Contains(got.Body.String(), run.ID) || got.Header().Get("ETag") == "" {
		t.Fatalf("GET %s: %d %s", loc, got.Code, got.Body)
	}
	var row map[string]json.RawMessage
	_ = json.Unmarshal(got.Body.Bytes(), &row)
	wire = map[string]bool{}
	for k := range row {
		wire[k] = true
	}
	if !reflect.DeepEqual(wire, keysOf(ReadyRow{})) {
		t.Fatalf("columns of a run %v, described %v", wire, keysOf(ReadyRow{}))
	}
	if again := l.Call("GET", loc, "", "If-None-Match", got.Header().Get("ETag")); again.Code != 304 {
		t.Fatalf("If-None-Match: %d", again.Code)
	}
	filter := "/api/v2/reports/ready?filter[id]=" + run.ID
	if p := resttest.ListOf(t, l.Call("GET", filter, ""), "runs"); p.Total != 1 || len(p.Items) != 1 {
		t.Fatalf("the run in the list: %d %v", p.Total, p.Items)
	}

	// another user: refused both builds, does not see the administrator's run
	_, user, password := l.MakeUser(t, "report", "go-report-"+tag+"@example.com")
	s := resttest.StartAs(t, "go-report-test", user, password, mod)
	for _, path := range []string{"/api/v2/reports/" + report + "/actions/build", "/api/v2/reports/" + report + "/actions/build-form"} {
		if rec := s.Call("POST", path, `{}`); rec.Code != 400 || codeOf(rec.Body.Bytes()) != "ERR-400-001" {
			t.Fatalf("%s as another user: %d %s", path, rec.Code, rec.Body)
		}
	}
	if rec := s.Call("GET", loc, ""); rec.Code != 404 {
		t.Fatalf("the administrator's run as another user: %d %s", rec.Code, rec.Body)
	}
	var page resttest.Page
	rec := s.Call("GET", filter, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || rec.Code != 200 || page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("the administrator's run in another user's list: %d %s", rec.Code, rec.Body)
	}
}
