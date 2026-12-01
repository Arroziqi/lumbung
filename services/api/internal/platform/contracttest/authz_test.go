package contracttest

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestRoleOf(t *testing.T) {
	for who, want := range map[string]string{
		"owner reads":                      Owner,
		"member creates (AC-014-4)":        Member,
		"non-member lists":                 NonMember,
		"anonymous updates":                Anonymous,
		"non-creator member edits owner's": NonCreator,
		"only owner leaves":                "",
		"unknown period":                   "",
		"members":                          "",
		"anyone previews an unknown token": "",
		"Owner sets same role":             Owner,
	} {
		if got := RoleOf(who); got != want {
			t.Errorf("RoleOf(%q) = %q; want %q", who, got, want)
		}
	}
}

func TestRow_CountsOnlyAuthorizationOutcomes(t *testing.T) {
	path := "/households/00000000-0000-0000-0000-000000000001/reports/monthly?period=2027-01"
	Row(t, "GET", path, "owner bad period", 422)
	Row(t, "GET", path, "unknown period", 200)
	rolesMu.Lock()
	n := len(roles["getMonthlyReport"])
	rolesMu.Unlock()
	if n != 0 {
		t.Fatalf("validation rows were counted: %d roles", n)
	}
	Row(t, "GET", path, "owner reads", 200)
	rolesMu.Lock()
	ok := roles["getMonthlyReport"][Owner]
	rolesMu.Unlock()
	if !ok {
		t.Fatal("an owner 200 row was not counted")
	}
}

// Household-scoped operations need all four roles; other protected ones need anonymous;
// public ones need none (testing strategy §4).
func TestRequirements(t *testing.T) {
	reqs := map[string][]string{}
	for _, m := range Modules {
		for _, r := range Requirements(t, m, map[string][]string{"updateTransaction": {NonCreator}}) {
			reqs[r.Operation] = r.Roles
		}
	}
	if got := reqs["getDashboard"]; !slices.Equal(got, []string{Anonymous, NonMember, Member, Owner}) {
		t.Errorf("getDashboard needs %v", got)
	}
	if got := reqs["getMe"]; !slices.Equal(got, []string{Anonymous}) {
		t.Errorf("getMe needs %v", got)
	}
	if got := reqs["updateTransaction"]; !slices.Contains(got, NonCreator) {
		t.Errorf("updateTransaction needs %v", got)
	}
	for _, public := range []string{"register", "login", "previewInvitation"} {
		if _, ok := reqs[public]; ok {
			t.Errorf("public operation %s must need no role", public)
		}
	}
}

// Every operation belongs to a module, and every module's tests call AssertAuthz for its
// tag, so a new operation cannot ship without authorization rows.
func TestEveryOperationIsGuardedByAModuleGate(t *testing.T) {
	once.Do(load)
	if errLd != nil {
		t.Fatal(errLd)
	}
	for path, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			if len(op.Tags) != 1 || !slices.Contains(Modules, op.Tags[0]) {
				t.Errorf("%s %s (%s): tags %v; want exactly one of %v", method, path, op.OperationID, op.Tags, Modules)
			}
		}
	}
	_, file, _, _ := runtime.Caller(0)
	modules := filepath.Join(filepath.Dir(file), "../../modules")
	for _, m := range Modules {
		files, _ := filepath.Glob(filepath.Join(modules, m, "*_test.go"))
		found := false
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), `contracttest.AssertAuthz(t, "`+m+`"`) {
				found = true
			}
		}
		if !found {
			t.Errorf("module %s: no test calls contracttest.AssertAuthz(t, %q, …)", m, m)
		}
	}
}
