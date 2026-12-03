package rules_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"animus-mundi/pkg/toolchain/linter/rules"
)

func TestRulesLint(t *testing.T) {
	repoRoot, err := filepath.Abs("../../../../")
	if err != nil {
		t.Fatalf("failed to resolve repo root: %v", err)
	}

	ok, err := rules.Lint(repoRoot, nil)
	if err != nil {
		t.Fatalf("unexpected error during rules lint: %v", err)
	}
	if !ok {
		t.Errorf("expected rules lint to pass, but failed")
	}
}

// Reads covers FRD 01 and the Go files under pkg/engine (directive #172).
func TestReads(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"docs/frd/01_game_rules_frd.md", true},
		{"pkg/engine/x.go", true},
		{"pkg/engine/x_test.go", true},
		{"pkg/sim/x.go", false},
	}
	for _, c := range cases {
		if got := rules.Reads(c.path); got != c.want {
			t.Errorf("rules.Reads(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

// Tests for T-0366 (directive #209, ADR 0011): Analyze walks every _test.go file
// under EngineDir and reports problem locations relative to EngineDir. Case 7
// (real repository coverage unchanged, regression guard) is checked by TestRulesLint
// above and by running cardtown lint rules.

func setupRulesFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	frdPath := filepath.Join(root, "docs", "frd", "01_Game_Rules_FRD.md")
	if err := os.MkdirAll(filepath.Dir(frdPath), 0755); err != nil {
		t.Fatalf("mkdir frd: %v", err)
	}
	const frd = "# FRD 01\n\n#### FR-AAA-001 One\n#### FR-AAA-002 Two\n#### FR-AAA-003 Three\n#### FR-AAA-004 Four\n"
	if err := os.WriteFile(frdPath, []byte(frd), 0644); err != nil {
		t.Fatalf("write FRD 01: %v", err)
	}
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return root
}

// 1. A TestFR_AAA_001_InRuleTests in pkg/engine/ruletests/x_test.go -> Tests["FR-AAA-001"] is [TestFR_AAA_001_InRuleTests].
func TestAnalyze_Case01_RuleTestsSubfolder(t *testing.T) {
	root := setupRulesFixture(t, map[string]string{
		"pkg/engine/ruletests/x_test.go": "package x\n\nfunc TestFR_AAA_001_InRuleTests(t *testing.T) {}\n",
	})
	cov, err := rules.Analyze(root)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(cov.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", cov.Problems)
	}
	want := []string{"TestFR_AAA_001_InRuleTests"}
	if !slices.Equal(cov.Tests["FR-AAA-001"], want) {
		t.Fatalf("Tests[FR-AAA-001] = %v, want %v", cov.Tests["FR-AAA-001"], want)
	}
}

// 2. A TestFR_AAA_002_InCardTests in pkg/engine/cardtests/y_test.go -> Tests["FR-AAA-002"] is [TestFR_AAA_002_InCardTests].
func TestAnalyze_Case02_CardTestsSubfolder(t *testing.T) {
	root := setupRulesFixture(t, map[string]string{
		"pkg/engine/cardtests/y_test.go": "package x\n\nfunc TestFR_AAA_002_InCardTests(t *testing.T) {}\n",
	})
	cov, err := rules.Analyze(root)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(cov.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", cov.Problems)
	}
	want := []string{"TestFR_AAA_002_InCardTests"}
	if !slices.Equal(cov.Tests["FR-AAA-002"], want) {
		t.Fatalf("Tests[FR-AAA-002] = %v, want %v", cov.Tests["FR-AAA-002"], want)
	}
}

// 3. A TestFR_AAA_003_InSim in pkg/sim/z_test.go -> Tests["FR-AAA-003"] is empty (outside pkg/engine; regression guard).
func TestAnalyze_Case03_OutsideEngineIgnored(t *testing.T) {
	root := setupRulesFixture(t, map[string]string{
		"pkg/sim/z_test.go": "package x\n\nfunc TestFR_AAA_003_InSim(t *testing.T) {}\n",
	})
	cov, err := rules.Analyze(root)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(cov.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", cov.Problems)
	}
	if len(cov.Tests["FR-AAA-003"]) != 0 {
		t.Fatalf("Tests[FR-AAA-003] = %v, want empty", cov.Tests["FR-AAA-003"])
	}
}

// 4. A TestFR_AAA_004_TopLevel in pkg/engine/w_test.go -> Tests["FR-AAA-004"] is [TestFR_AAA_004_TopLevel] (regression guard).
func TestAnalyze_Case04_TopLevelEngineTest(t *testing.T) {
	root := setupRulesFixture(t, map[string]string{
		"pkg/engine/w_test.go": "package x\n\nfunc TestFR_AAA_004_TopLevel(t *testing.T) {}\n",
	})
	cov, err := rules.Analyze(root)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(cov.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", cov.Problems)
	}
	want := []string{"TestFR_AAA_004_TopLevel"}
	if !slices.Equal(cov.Tests["FR-AAA-004"], want) {
		t.Fatalf("Tests[FR-AAA-004] = %v, want %v", cov.Tests["FR-AAA-004"], want)
	}
}

// 5. A func TestFR_AAA_001_NotATest line in a non-test file pkg/engine/ruletests/doc.go -> not counted (regression guard).
func TestAnalyze_Case05_NonTestFileIgnored(t *testing.T) {
	root := setupRulesFixture(t, map[string]string{
		"pkg/engine/ruletests/doc.go": "package x\n\nfunc TestFR_AAA_001_NotATest(t *testing.T) {}\n",
	})
	cov, err := rules.Analyze(root)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(cov.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", cov.Problems)
	}
	if len(cov.Tests["FR-AAA-001"]) != 0 {
		t.Fatalf("Tests[FR-AAA-001] = %v, want empty", cov.Tests["FR-AAA-001"])
	}
}

// 6. Problem location is the file's slash-separated path relative to EngineDir: (ruletests/x_test.go:3) in a subfolder and (w_test.go:3) at the top level.
func TestAnalyze_Case06_ProblemLocationRelativeToEngineDir(t *testing.T) {
	root := setupRulesFixture(t, map[string]string{
		"pkg/engine/ruletests/x_test.go": "package x\n\nfunc TestFR_ZZZ_001_Bad(t *testing.T) {}\n",
	})
	cov, err := rules.Analyze(root)
	if err != nil {
		t.Fatalf("Analyze subfolder: %v", err)
	}
	if len(cov.Problems) != 1 ||
		!strings.Contains(cov.Problems[0], "(ruletests/x_test.go:3)") ||
		!strings.Contains(cov.Problems[0], "FR-ZZZ-001, which FRD 01 does not define") {
		t.Fatalf("subfolder Problems = %v, want one problem with (ruletests/x_test.go:3) and FR-ZZZ-001", cov.Problems)
	}

	topRoot := setupRulesFixture(t, map[string]string{
		"pkg/engine/w_test.go": "package x\n\nfunc TestFR_ZZZ_001_TopBad(t *testing.T) {}\n",
	})
	topCov, err := rules.Analyze(topRoot)
	if err != nil {
		t.Fatalf("Analyze top-level: %v", err)
	}
	if len(topCov.Problems) != 1 ||
		!strings.Contains(topCov.Problems[0], "(w_test.go:3)") ||
		!strings.Contains(topCov.Problems[0], "FR-ZZZ-001, which FRD 01 does not define") {
		t.Fatalf("top-level Problems = %v, want one problem with (w_test.go:3) and FR-ZZZ-001", topCov.Problems)
	}
}
