package rest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmptyRoute(t *testing.T) {
	mux := http.NewServeMux()
	for _, verb := range []string{"DELETE", "POST"} {
		HandleEmpty(mux, verb+" /", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }, "key")
		for _, tc := range []struct {
			query, body string
			status      int
		}{
			{"?key=x&_=1&utm_source=a&cacheBust=1", "{}", 204},
			{"", "", 204}, {"?nosuchkey=1", "", 400}, {"?bad[x]=1", "", 400}, {"?key[x]=1", "", 400},
			{"", `{"x":null}`, 400}, {"", "{} {}", 400}, {"", "null", 400}, {"", "[]", 400},
		} {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(verb, "/"+tc.query, strings.NewReader(tc.body)))
			if w.Code != tc.status || (tc.status == 400 && (tc.query != "" || strings.Contains(tc.body, "x")) && !strings.Contains(w.Body.String(), "ERR-400-061")) {
				t.Errorf("%s %+v: %d %s", verb, tc, w.Code, w.Body)
			}
		}
	}
}

func TestReadBodyEnd(t *testing.T) {
	for _, tail := range []string{"", " \n", " {}", "null", "!", " ]"} {
		_, err := ReadBody(httptest.NewRequest("POST", "/", strings.NewReader(`{"key":1}`+tail)), &struct{ Key int }{})
		if (err == nil) != (strings.TrimSpace(tail) == "") {
			t.Errorf("tail %q: %v", tail, err)
		}
	}
}
