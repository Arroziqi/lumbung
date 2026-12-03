package contracttest

import (
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// Authorization suite (testing strategy §4, SRS §4). Every module's authorization matrix
// records its rows with Row; the module's coverage test then calls AssertAuthz, which
// enumerates the module's operations from the contract and fails when one lacks a role.

// Roles of the authorization suite.
const (
	Anonymous  = "anonymous"   // no token: 401
	NonMember  = "non-member"  // valid token, not in the household: 404 (SRS-HH-013)
	Member     = "member"      // allowed (2xx) or forbidden (403) per SRS §4
	Owner      = "owner"       // allowed (2xx)
	NonCreator = "non-creator" // a member changing someone else's transaction: 403
)

// Modules are the contract tags; each module's coverage test asserts its own tag.
var Modules = []string{"identity", "household", "ledger", "budgeting", "reporting", "capture"}

var (
	rolesMu sync.Mutex
	roles   = map[string]map[string]bool{} // operation ID → roles seen
)

// RoleOf names the role of a matrix row from its label: the first words "anonymous",
// "non-member", "non-creator", "owner" or "member". Other labels ("unknown period",
// "bad date", "only owner leaves") are validation or rule rows and name no role.
func RoleOf(who string) string {
	w := strings.ToLower(strings.TrimSpace(who))
	for _, r := range []string{NonCreator, NonMember, Anonymous, Owner, Member} {
		if w == r || strings.HasPrefix(w, r+" ") {
			return r
		}
	}
	return ""
}

// allowed reports whether a status is what the role must get (testing strategy §4).
func allowed(role string, status int) bool {
	switch role {
	case Anonymous:
		return status == 401
	case NonMember:
		return status == 404
	case Member:
		return status/100 == 2 || status == 403
	case Owner:
		return status/100 == 2
	case NonCreator:
		return status == 403
	}
	return false
}

// Row records one authorization matrix row that has already been asserted. path is
// relative to /api/v1 and may carry a query. The row counts for its role only when the
// status is the role's authorization outcome; validation and rule rows ("owner bad
// status filter" → 422, "owner revokes unknown" → 404) and labels without a role are
// not counted.
func Row(t testing.TB, method, path, who string, status int) {
	t.Helper()
	role := RoleOf(who)
	if role == "" || !allowed(role, status) {
		return
	}
	op := operationID(t, method, path)
	rolesMu.Lock()
	defer rolesMu.Unlock()
	if roles[op] == nil {
		roles[op] = map[string]bool{}
	}
	roles[op][role] = true
}

func operationID(t testing.TB, method, path string) string {
	t.Helper()
	once.Do(load)
	if errLd != nil {
		t.Fatalf("load contract: %v", errLd)
	}
	req := httptest.NewRequest(method, "http://api.test/api/v1"+path, nil)
	route, _, err := router.FindRoute(req)
	if err != nil {
		t.Fatalf("%s %s: not in contract: %v", method, path, err)
	}
	return route.Operation.OperationID
}

// Requirement is one operation and the roles its matrix must contain.
type Requirement struct {
	Operation string
	Roles     []string
}

// Requirements lists, for the operations tagged `tag`, the roles the authorization suite
// needs: household-scoped operations (path with {householdId}) need anonymous,
// non-member, member and owner; other protected operations need anonymous; public
// operations (security: []) need none. extra adds roles per operation ID.
func Requirements(t testing.TB, tag string, extra map[string][]string) []Requirement {
	t.Helper()
	once.Do(load)
	if errLd != nil {
		t.Fatalf("load contract: %v", errLd)
	}
	var out []Requirement
	for path, item := range doc.Paths.Map() {
		for _, op := range item.Operations() {
			if !hasTag(op, tag) {
				continue
			}
			var need []string
			switch {
			case strings.Contains(path, "{householdId}"):
				need = []string{Anonymous, NonMember, Member, Owner}
			case !public(op):
				need = []string{Anonymous}
			}
			need = append(need, extra[op.OperationID]...)
			if len(need) > 0 {
				out = append(out, Requirement{Operation: op.OperationID, Roles: need})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Operation < out[j].Operation })
	return out
}

// AssertAuthz fails for every operation tagged `tag` whose matrix lacks a required role.
// Call it after the module's matrix tests ran in the same test binary.
func AssertAuthz(t testing.TB, tag string, extra map[string][]string) {
	t.Helper()
	rolesMu.Lock()
	defer rolesMu.Unlock()
	for _, r := range Requirements(t, tag, extra) {
		var missing []string
		for _, role := range r.Roles {
			if !roles[r.Operation][role] {
				missing = append(missing, role)
			}
		}
		if len(missing) > 0 {
			t.Errorf("operation %s has no authorization row for: %s", r.Operation, strings.Join(missing, ", "))
		}
	}
}

func hasTag(op *openapi3.Operation, tag string) bool {
	for _, x := range op.Tags {
		if x == tag {
			return true
		}
	}
	return false
}

// public is true for operations that opt out of the global bearer security.
func public(op *openapi3.Operation) bool {
	return op.Security != nil && len(*op.Security) == 0
}
