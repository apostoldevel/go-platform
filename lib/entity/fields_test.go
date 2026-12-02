package entity

import (
	"context"
	"testing"

	"github.com/apostoldevel/go-platform/internal/entitytest"
	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/apostoldevel/go-platform/lib/rest"
	"github.com/jackc/pgx/v5"
)

// reachedDB answers a request that passed every check before the database:
// it counts the transactions it was asked for and runs none.
type reachedDB struct{ n int }

func (d *reachedDB) Do(context.Context, pgtx.Session, *pgtx.Request, func(context.Context, pgx.Tx) error) error {
	d.n++
	return nil
}

func thingWith(t *testing.T, d rest.Doer, row any) *Module {
	t.Helper()
	return New(Entity{
		Name: "thing_kind", Prefix: "/api/v2/thing-kinds",
		Resource: rest.Resource{Prefix: "/api/v2/thing-kinds", GetFn: "api.get_thing", ListFn: "api.list_thing", CountFn: "api.count_thing"},
		SetFn:    "api.set_thing", NewBody: func() rest.Body { return &thingBody{} },
		SearchFields: []string{"name", "code"}, Row: row,
	}, Config{Doer: d})
}

const thingBase = "/api/v2/thing-kinds"

// An unknown name in `fields` of a list, a get or the methods of an entity
// that declares its Row is refused before the database, with the code v1
// gives it.
func TestFields_UnknownNameIsRefusedBeforeTheDatabase(t *testing.T) {
	h := entitytest.Srv(t, thingWith(t, entitytest.NoDB{T: t}, thingRow{}))
	for _, path := range []string{thingBase + "?fields=id,nme", thingBase + "/" + entitytest.ID + "?fields=nme", thingBase + "/" + entitytest.ID + "/methods?fields=nme"} {
		p := entitytest.ProblemOf(t, entitytest.Do(h, "GET", path, ""), 400)
		if p["code"] != "ERR-400-065" {
			t.Fatalf("%s: %v", path, p)
		}
	}
}

// The other direction: the view's own names reach the database, and so does
// a name on an entity that declares no Row (nothing to check it against).
func TestFields_KnownNamesAndNoRowReachTheDatabase(t *testing.T) {
	for _, c := range []struct {
		row  any
		path string
	}{
		{thingRow{}, thingBase + "?fields=id,name"},
		{thingRow{}, thingBase + "/" + entitytest.ID + "?fields=code"},
		{thingRow{}, thingBase + "/" + entitytest.ID + "/methods?fields=id,code"},
		{nil, thingBase + "?fields=anything"},
		{nil, thingBase + "/" + entitytest.ID + "?fields=anything"},
	} {
		db := &reachedDB{}
		h := entitytest.Srv(t, thingWith(t, db, c.row))
		entitytest.Do(h, "GET", c.path, "")
		if db.n == 0 {
			t.Fatalf("%s (row %T): refused before the database", c.path, c.row)
		}
	}
}
