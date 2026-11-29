//go:build integration

package current

import (
	"fmt"
	"testing"
	"time"
)

// PATCH /me writes the caller's own profile: the answer and the next request
// both show it, and a key that is absent leaves its value. The names stay: the
// base of a run is thrown away.
func TestIntegration_PatchOwnProfile(t *testing.T) {
	l := live(t)
	before := getMe(t, l)
	mark := fmt.Sprint(time.Now().UnixNano())
	patch := func(body string, want map[string]string) {
		t.Helper()
		rec := l.Call("PATCH", "/api/v2/me", body)
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", body, rec.Code, rec.Body)
		}
		after := getMe(t, l)
		if after.User["id"] != before.User["id"] {
			t.Fatalf("the user of the session changed: %v", after.User["id"])
		}
		for k, v := range want {
			if after.User[k] != v {
				t.Fatalf("%s: %s is %v, want %q", body, k, after.User[k], v)
			}
		}
	}
	names := map[string]string{"family_name": "F" + mark, "given_name": "G" + mark, "patronymic_name": "P" + mark, "picture": "p" + mark + ".png"}
	patch(fmt.Sprintf(`{"family_name":%q,"given_name":%q,"patronymic_name":%q,"picture":%q}`, names["family_name"], names["given_name"], names["patronymic_name"], names["picture"]), names)
	names["given_name"] = "H" + mark
	patch(fmt.Sprintf(`{"given_name":%q}`, names["given_name"]), names)
	names["patronymic_name"] = ""
	patch(`{"patronymic_name":"","family_name":null}`, names)
}
