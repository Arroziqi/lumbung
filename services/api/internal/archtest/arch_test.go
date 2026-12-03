package archtest

import (
	"bytes"
	"encoding/json"
	"io"
	"os/exec"
	"strings"
	"testing"
)

func TestBoundaries(t *testing.T) {
	out, err := exec.Command("go", "list", "-json", "lumbung/services/api/...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var pkgs []Pkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p Pkg
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	if len(pkgs) < 10 {
		t.Fatalf("only %d packages listed; is the module path right?", len(pkgs))
	}
	if v := Violations(pkgs); len(v) > 0 {
		t.Fatalf("architecture violations:\n%s", strings.Join(v, "\n"))
	}
}

// The rules themselves must catch each kind of violation.
func TestRulesCatchViolations(t *testing.T) {
	t.Parallel()
	r := root
	cases := []Pkg{
		{r + "kernel/money", []string{r + "platform/database"}},
		{r + "platform/events", []string{r + "modules/ledger"}},
		{r + "modules/ledger/internal/domain", []string{"github.com/jackc/pgx/v5"}},
		{r + "modules/ledger/internal/domain", []string{r + "platform/clock"}},
		{r + "modules/ledger/internal/app", []string{r + "modules/ledger/internal/adapters/postgres"}},
		{r + "modules/ledger/internal/app", []string{"net/http"}},
		{r + "modules/budgeting/internal/app", []string{r + "modules/ledger/internal/domain"}},
		{r + "modules/ledger", []string{r + "bootstrap"}},
		{r + "modules/capture/internal/adapters/xlsx", []string{"github.com/xuri/excelize/v2"}},
		{r + "modules/capture/internal/adapters/delimited", []string{r + "kernel/money"}},
	}
	for _, c := range cases {
		if v := Violations([]Pkg{c}); len(v) != 1 {
			t.Errorf("%s → %v: want 1 violation, got %v", c.ImportPath, c.Imports, v)
		}
	}
	ok := []Pkg{
		{r + "modules/budgeting/internal/app", []string{r + "modules/ledger", r + "kernel/money", r + "platform/database"}},
		{r + "modules/ledger/internal/domain", []string{"errors", r + "kernel/quantity"}},
		{"lumbung/services/api/cmd/api", []string{r + "bootstrap"}},
		{r + "modules/capture/internal/adapters/xlsx", []string{"archive/zip", "encoding/xml", r + "modules/capture/internal/domain/sheet"}},
	}
	if v := Violations(ok); len(v) != 0 {
		t.Errorf("false positives: %v", v)
	}
}
