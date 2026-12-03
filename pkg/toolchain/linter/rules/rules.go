package rules

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"animus-mundi/pkg/toolchain/specdoc"
)

var (
	subsumedRow   = regexp.MustCompile(`^\| \*\*(FR-[A-Z]{3}-\d{3}[a-z]?)\*\*.*Subsumed by`)
	testNameRegex = regexp.MustCompile(`^func (TestFR_([A-Z]{3})_(\d{3}[a-z]?)\w*)\(`)
	coversRegex   = regexp.MustCompile(`^// Covers: (.+)$`)

	// EngineDir holds the executable rules and their scenario tests, subfolders included.
	EngineDir = filepath.Join("pkg", "engine")
)

// Coverage maps each active FRD 01 requirement to the scenario tests that exercise it.
type Coverage struct {
	Active   []string
	Tests    map[string][]string
	Problems []string
}

// Analyze reads FRD 01 and the TestFR_* scenario tests in every _test.go file
// under EngineDir, subfolders included.
func Analyze(repoRoot string) (*Coverage, error) {
	defined, subsumed, err := frdRequirements(filepath.Join(repoRoot, specdoc.FRDDir, specdoc.RulesFRD))
	if err != nil {
		return nil, err
	}
	cov := &Coverage{Tests: map[string][]string{}}
	for id := range defined {
		if !subsumed[id] {
			cov.Active = append(cov.Active, id)
		}
	}
	sort.Strings(cov.Active)

	engineRoot := filepath.Join(repoRoot, EngineDir)
	var files []string
	if _, err := os.Stat(engineRoot); err == nil {
		err = filepath.WalkDir(engineRoot, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(engineRoot, path)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	sort.Strings(files)
	for _, rel := range files {
		lines, err := specdoc.ReadLines(filepath.Join(engineRoot, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		// A "// Covers: FR-..., FR-..." comment directly above a test adds
		// the requirements it also exercises beyond the one in its name.
		var covers []string
		for i, line := range lines {
			if c := coversRegex.FindStringSubmatch(line); c != nil {
				covers = append(covers, specdoc.ReqRegex.FindAllString(c[1], -1)...)
				continue
			}
			m := testNameRegex.FindStringSubmatch(line)
			if m == nil {
				if !strings.HasPrefix(line, "//") {
					covers = nil
				}
				continue
			}
			where := fmt.Sprintf("%s:%d", rel, i+1)
			for _, id := range append([]string{fmt.Sprintf("FR-%s-%s", m[2], m[3])}, covers...) {
				switch {
				case !defined[id]:
					cov.Problems = append(cov.Problems, fmt.Sprintf("%s (%s) names %s, which FRD 01 does not define", m[1], where, id))
				case subsumed[id]:
					cov.Problems = append(cov.Problems, fmt.Sprintf("%s (%s) names %s, which is subsumed; use its canonical owner", m[1], where, id))
				default:
					cov.Tests[id] = append(cov.Tests[id], m[1])
				}
			}
			covers = nil
		}
	}
	return cov, nil
}

// Lint fails when a scenario test names a requirement FRD 01 does not own as
// active, and reports which active requirements have no executable test yet.
func Lint(repoRoot string, _ []string) (bool, error) {
	fmt.Println("==========================================================")
	fmt.Println("  CARD TOWN LINTER: EXECUTABLE RULES TRACEABILITY          ")
	fmt.Println("==========================================================")
	cov, err := Analyze(repoRoot)
	if err != nil {
		return false, err
	}

	var untested []string
	for _, id := range cov.Active {
		if len(cov.Tests[id]) == 0 {
			untested = append(untested, id)
		}
	}
	covered := len(cov.Active) - len(untested)
	fmt.Printf("  %d of %d active FRD 01 requirements have a TestFR_* scenario test.\n", covered, len(cov.Active))
	if len(untested) > 0 {
		fmt.Printf("  Not yet executable: %s\n", strings.Join(untested, ", "))
	}
	fmt.Println()

	if len(cov.Problems) > 0 {
		for _, p := range cov.Problems {
			fmt.Printf("  [ERROR] %s\n", p)
		}
		fmt.Printf("\n  [FAIL] %d scenario test name(s) do not trace to an active FRD 01 requirement.\n", len(cov.Problems))
		fmt.Println("==========================================================")
		return false, nil
	}
	fmt.Println("  [PASS] Every scenario test traces to an active FRD 01 requirement.")
	fmt.Println("==========================================================")
	return true, nil
}

// Reads reports whether a change to path (repo-relative, slash-separated and lower-cased)
// can affect the rules linter: FRD 01, or a Go file under EngineDir.
func Reads(path string) bool {
	return path == strings.ToLower(specdoc.FRDDir+"/"+specdoc.RulesFRD) ||
		(strings.HasPrefix(path, strings.ToLower(filepath.ToSlash(EngineDir))+"/") && strings.HasSuffix(path, ".go"))
}

func frdRequirements(path string) (defined, subsumed map[string]bool, err error) {
	lines, err := specdoc.ReadLines(path)
	if err != nil {
		return nil, nil, err
	}
	defined, subsumed = map[string]bool{}, map[string]bool{}
	for _, line := range lines {
		if m := subsumedRow.FindStringSubmatch(line); m != nil {
			subsumed[m[1]] = true
		}
		if specdoc.DefLineRegex.MatchString(line) {
			for _, id := range specdoc.ReqRegex.FindAllString(line, -1) {
				defined[id] = true
			}
		}
	}
	return defined, subsumed, nil
}
