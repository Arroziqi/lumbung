// Package archtest enforces module and layer boundaries (ADR-0002, backend architecture
// §2.1) with a plain Go test, so `go test ./...` fails on a forbidden import.
package archtest

import (
	"fmt"
	"strings"
)

const root = "lumbung/services/api/internal/"

// Pkg is a package and its direct imports.
type Pkg struct {
	ImportPath string
	Imports    []string
}

// isStd reports a standard-library import. The module path "lumbung/..." has no dot,
// so it is excluded explicitly.
func isStd(p string) bool {
	return !strings.HasPrefix(p, "lumbung/") && !strings.Contains(strings.SplitN(p, "/", 2)[0], ".")
}

// moduleOf returns ("ledger", rest) for ".../internal/modules/ledger/...".
func moduleOf(p string) (string, string, bool) {
	rest, ok := strings.CutPrefix(p, root+"modules/")
	if !ok {
		return "", "", false
	}
	name, sub, _ := strings.Cut(rest, "/")
	return name, sub, true
}

// Violations returns one message per forbidden import.
func Violations(pkgs []Pkg) []string {
	var out []string
	bad := func(p Pkg, imp, rule string) {
		out = append(out, fmt.Sprintf("%s imports %s: %s", p.ImportPath, imp, rule))
	}
	for _, p := range pkgs {
		for _, imp := range p.Imports {
			switch {
			case strings.HasPrefix(p.ImportPath, root+"kernel"):
				if !isStd(imp) && !strings.HasPrefix(imp, root+"kernel") && imp != "github.com/google/uuid" {
					bad(p, imp, "kernel may import only the standard library, kernel and uuid")
				}
			case strings.HasPrefix(p.ImportPath, root+"platform"):
				if strings.HasPrefix(imp, root+"modules") || strings.HasPrefix(imp, root+"bootstrap") {
					bad(p, imp, "platform must not import modules or bootstrap")
				}
			}
			if strings.HasPrefix(imp, root+"bootstrap") && !strings.HasPrefix(p.ImportPath, "lumbung/services/api/cmd/") && !strings.HasPrefix(p.ImportPath, root+"bootstrap") {
				bad(p, imp, "only cmd may import bootstrap")
			}
			m, sub, ok := moduleOf(p.ImportPath)
			if !ok {
				continue
			}
			if om, osub, ok := moduleOf(imp); ok && om != m && strings.HasPrefix(osub, "internal") {
				bad(p, imp, "modules may use other modules only through their public root package")
			}
			switch {
			case strings.HasPrefix(sub, "internal/domain"):
				allowed := (isStd(imp) && imp != "net/http" && imp != "database/sql") ||
					strings.HasPrefix(imp, root+"kernel") ||
					strings.HasPrefix(imp, root+"modules/"+m+"/internal/domain") ||
					imp == "github.com/google/uuid"
				if !allowed {
					bad(p, imp, "domain may import only the standard library and kernel")
				}
			case m == "capture" && (strings.HasPrefix(sub, "internal/adapters/xlsx") || strings.HasPrefix(sub, "internal/adapters/delimited")):
				if !isStd(imp) && !strings.HasPrefix(imp, root+"modules/capture/internal/domain/sheet") {
					bad(p, imp, "the import readers may use only the standard library and the sheet package (ADR-0028)")
				}
			case strings.HasPrefix(sub, "internal/app"):
				if strings.Contains(imp, "/internal/adapters") || imp == "net/http" ||
					strings.HasPrefix(imp, "github.com/jackc/pgx") || strings.HasPrefix(imp, "github.com/go-chi") {
					bad(p, imp, "app must not import adapters, net/http, pgx or chi")
				}
			}
		}
	}
	return out
}
