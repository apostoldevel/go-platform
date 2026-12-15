package pgtx

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestLogRequestPayload(t *testing.T) {
	const raw = `{"form":{"nested":[{"PaSsWoRd":"sample","Access_Token":123,"CoDe":null,"TiCkEt":"sample","count":9007199254740993},[true,null,"text",{"code":"item-7"}]]},"key":"example","type":"object"}`
	const want = `{"form":{"nested":[{"Access_Token":"***","CoDe":"***","PaSsWoRd":"***","TiCkEt":"***","count":9007199254740993},[true,null,"text",{"code":"item-7"}]]},"key":"example","type":"object"}`
	tx := &journalPayloadTx{}
	req := &Request{Method: "POST", Path: "/api/v2/example", Payload: []byte(raw)}
	if err := (&Runner{}).logRequest(context.Background(), tx, req, time.Now(), 200, ""); err != nil {
		t.Fatal(err)
	}
	if string(tx.payload) != want {
		t.Fatal("journal payload does not match the expected fields and types")
	}
	if string(req.Payload) != raw {
		t.Fatal("request payload was changed")
	}
}

type journalPayloadTx struct {
	pgx.Tx
	payload []byte
}

func (tx *journalPayloadTx) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	tx.payload, _ = args[2].([]byte)
	return journalIDRow{}
}

type journalIDRow struct{}

func (journalIDRow) Scan(dest ...any) error {
	*dest[0].(*int64) = 1
	return nil
}
