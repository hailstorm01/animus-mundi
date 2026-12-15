package fences_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"animus-mundi/pkg/toolchain/linter/fences"
)

func setupFixtureRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	cardsDir := filepath.Join(dir, "data", "cards")
	if err := os.MkdirAll(cardsDir, 0755); err != nil {
		t.Fatalf("mkdir cards: %v", err)
	}

	unitsCSV := `name,cardType,faction,subtypes,requisitionCost,tacticsCost,deploymentZones,rulesText,power,health,requisitionYield,tacticsYield,rarity,needsRework
Chainbreaker Phalanx,UNIT,PATH,Soldier,3,0,MAIN_THEATER,"Rules",3,3,0,0,COMMON,false
Rift,HEADQUARTERS,ANIMUS,--,0,0,HEADQUARTERS,"Rules",0,20,0,0,HQ,false
Scratch Company,UNIT,NEUTRAL,Token,0,0,MAIN_THEATER,"Rules",1,1,0,0,COMMON,false
`
	if err := os.WriteFile(filepath.Join(cardsDir, "units.csv"), []byte(unitsCSV), 0644); err != nil {
		t.Fatalf("write units.csv: %v", err)
	}

	maneuversCSV := `name,cardType,faction,requisitionCost,tacticsCost,rulesText,rarity,needsRework
Steel Rain,MANEUVER,PATH,2,0,"Rules",COMMON,false
Chainbreaker's Tenacity,MANEUVER,PATH,1,0,"Rules",COMMON,false
`
	if err := os.WriteFile(filepath.Join(cardsDir, "maneuvers.csv"), []byte(maneuversCSV), 0644); err != nil {
		t.Fatalf("write maneuvers.csv: %v", err)
	}

	engineDir := filepath.Join(dir, "pkg", "engine")
	if err := os.MkdirAll(engineDir, 0755); err != nil {
		t.Fatalf("mkdir engine: %v", err)
	}
	cleanGo := `package engine

func Clean() {}
`
	if err := os.WriteFile(filepath.Join(engineDir, "clean.go"), []byte(cleanGo), 0644); err != nil {
		t.Fatalf("write clean.go: %v", err)
	}

	frdDir := filepath.Join(dir, "docs", "frd")
	if err := os.MkdirAll(frdDir, 0755); err != nil {
		t.Fatalf("mkdir frd: %v", err)
	}
	matrixContent := `# Keyword Interaction Matrix

## Open Items (need a ruling)

| ID | Status | Reach | Question | Kernel today |
| :-- | :-: | :-: | :-- | :-- |
| KIM-B07 | ? | U | **Berserk stacking.** | n/a |

## Rulings

| ID | Ruling (2026-10-19) | FRD 01 | Pinned by |
| :-- | :-- | :-- | :-- |
| KIM-B01 | A Ward asset cannot be the Berserk secondary. | FR-KWD-002o | TestFR_KWD_002o |
`
	if err := os.WriteFile(filepath.Join(frdDir, "keyword_interaction_matrix.md"), []byte(matrixContent), 0644); err != nil {
		t.Fatalf("write matrix: %v", err)
	}

	designDir := filepath.Join(dir, "docs", "design", "survey")
	if err := os.MkdirAll(designDir, 0755); err != nil {
		t.Fatalf("mkdir design: %v", err)
	}
	surveyContent := `# Ability Survey

## 4. Ruling Questions

| ID | Question | Cards | Status |
| :--- | :--- | :--- | :--- |
| **R4a** | Repeated targets | Steel Rain | **Ruled: yes.** Each choice is independent. |
| **R7** | Open question | Future Card | Open |
`
	if err := os.WriteFile(filepath.Join(designDir, "m2_starter_set_ability_survey.md"), []byte(surveyContent), 0644); err != nil {
		t.Fatalf("write survey: %v", err)
	}

	return dir
}

func captureOutput(f func()) string {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	outC := make(chan string)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		outC <- buf.String()
	}()

	f()

	_ = w.Close()
	os.Stdout = oldStdout
	return <-outC
}

// 1. Engine files contain no card names and no markers -> Lint returns (true, nil) and prints [PASS].
func TestFences_Case01_NoCardNamesOrMarkers(t *testing.T) {
	repo := setupFixtureRepo(t)
	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected pass, got false")
	}
	if !strings.Contains(out, "[PASS]") {
		t.Fatalf("expected [PASS] in output, got:\n%s", out)
	}
}

// 2. pkg/engine/x.go has if c.Name == "Chainbreaker Phalanx" { -> (false, nil), with one [ERROR] line naming x.go:<line> and Chainbreaker Phalanx.
func TestFences_Case02_CardNameInCode(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

func Check(c struct{ Name string }) {
	if c.Name == "Chainbreaker Phalanx" {
	}
}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure, got true")
	}
	if !strings.Contains(out, "[ERROR]") || !strings.Contains(out, "x.go:4") || !strings.Contains(out, "Chainbreaker Phalanx") {
		t.Fatalf("expected [ERROR] with x.go:4 and Chainbreaker Phalanx, got:\n%s", out)
	}
	if n := strings.Count(out, "[ERROR]"); n != 1 {
		t.Fatalf("expected exactly one [ERROR] line, got %d:\n%s", n, out)
	}
}

// 3. A card name inside a comment (// mirrors Steel Rain) -> fails, same as case 2.
func TestFences_Case03_CardNameInComment(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

// mirrors Steel Rain
func Foo() {}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure, got true")
	}
	if !strings.Contains(out, "[ERROR]") || !strings.Contains(out, "x.go:3") || !strings.Contains(out, "Steel Rain") {
		t.Fatalf("expected [ERROR] with x.go:3 and Steel Rain, got:\n%s", out)
	}
}

// 4. A card name as a camelCase identifier (func chainbreakerPhalanxBonus()) -> fails.
func TestFences_Case04_CardNameInCamelCaseIdentifier(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

func chainbreakerPhalanxBonus() {}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure, got true")
	}
	if !strings.Contains(out, "[ERROR]") || !strings.Contains(out, "Chainbreaker Phalanx") {
		t.Fatalf("expected error naming Chainbreaker Phalanx, got:\n%s", out)
	}
}

// 5. A card name in a different case ("steel rain") -> fails.
func TestFences_Case05_CardNameDifferentCase(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

var name = "steel rain"
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure, got true")
	}
	if !strings.Contains(out, "[ERROR]") || !strings.Contains(out, "Steel Rain") {
		t.Fatalf("expected error naming Steel Rain, got:\n%s", out)
	}
}

// 6. An apostrophe name written without its apostrophe ("Chainbreakers Tenacity" for Chainbreaker's Tenacity) -> fails.
func TestFences_Case06_CardNameMissingApostrophe(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

var name = "Chainbreakers Tenacity"
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure, got true")
	}
	if !strings.Contains(out, "[ERROR]") || !strings.Contains(out, "Chainbreaker's Tenacity") {
		t.Fatalf("expected error naming Chainbreaker's Tenacity, got:\n%s", out)
	}
}

// 7. A single-word card name inside a longer word (drift := 0 with a card named Rift) -> passes.
func TestFences_Case07_SingleWordCardNameInsideLongerWord(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

func DriftCalc() {
	drift := 0
	_ = drift
}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected pass for 'drift', got false; output:\n%s", out)
	}
}

// 8. A single-word card name as a whole word (case "rift":) -> fails.
func TestFences_Case08_SingleWordCardNameWholeWord(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

func CheckRift(s string) {
	switch s {
	case "rift":
	}
}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure for whole word 'rift', got true")
	}
	if !strings.Contains(out, "[ERROR]") || !strings.Contains(out, "Rift") {
		t.Fatalf("expected error naming Rift, got:\n%s", out)
	}
}

// 9. "Scratch Company" in a string literal, a comment and HasSubtype("Scratch Company") -> passes (rules-object exemption).
func TestFences_Case09_RulesObjectExemption(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

// Scratch Company token
func HasSubtype(s string) bool { return s == "Scratch Company" }
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected Scratch Company to be exempted, but failed; output:\n%s", out)
	}
}

// 10. A card name in pkg/engine/x_test.go -> passes (test files are out of scope).
func TestFences_Case10_TestFilesOutOfScope(t *testing.T) {
	repo := setupFixtureRepo(t)
	testCode := `package engine_test

import "testing"

func TestCard(t *testing.T) {
	name := "Chainbreaker Phalanx"
	_ = name
}
`
	xTestPath := filepath.Join(repo, "pkg", "engine", "x_test.go")
	if err := os.WriteFile(xTestPath, []byte(testCode), 0644); err != nil {
		t.Fatalf("write x_test.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected test files to be out of scope, but failed; output:\n%s", out)
	}
}

// 11. A card name in pkg/engine/cards/y.go -> passes (subdirectories are out of scope).
func TestFences_Case11_SubdirectoriesOutOfScope(t *testing.T) {
	repo := setupFixtureRepo(t)
	subDir := filepath.Join(repo, "pkg", "engine", "cards")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("mkdir engine/cards: %v", err)
	}
	yCode := `package cards

var Name = "Chainbreaker Phalanx"
`
	yPath := filepath.Join(subDir, "y.go")
	if err := os.WriteFile(yPath, []byte(yCode), 0644); err != nil {
		t.Fatalf("write cards/y.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected subdirectories to be out of scope, but failed; output:\n%s", out)
	}
}

// 12. // OPEN(KIM-B07), where KIM-B07 is in ## Open Items -> passes.
func TestFences_Case12_MarkerOpenMatrixItem(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

// OPEN(KIM-B07)
func BerserkLogic() {}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected OPEN(KIM-B07) to pass, but failed; output:\n%s", out)
	}
}

// 13. // OPEN(KIM-B01), where KIM-B01 is only in ## Rulings -> fails, and the error says the item is ruled and the marker should be removed.
func TestFences_Case13_MarkerRuledMatrixItem(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

// OPEN(KIM-B01)
func WardLogic() {}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure for ruled KIM-B01, got true")
	}
	if !strings.Contains(out, "ruled") || !strings.Contains(out, "marker should be removed") {
		t.Fatalf("expected error saying item is ruled and marker should be removed, got:\n%s", out)
	}
}

// 14. // OPEN(KIM-Z99), which appears nowhere -> fails, and the error says the item is not in the matrix.
func TestFences_Case14_MarkerMissingMatrixItem(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

// OPEN(KIM-Z99)
func Unknown() {}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure for unknown KIM-Z99, got true")
	}
	if !strings.Contains(out, "not in the matrix") {
		t.Fatalf("expected error saying item is not in the matrix, got:\n%s", out)
	}
}

// 15. // OPEN(SVY-R7) with an open survey row **R7** -> passes. // OPEN(SVY-R4a) where **R4a**'s status is **Ruled: yes.** -> fails as ruled.
func TestFences_Case15_MarkerSurveyItems(t *testing.T) {
	repo := setupFixtureRepo(t)
	// Part 1: open survey item passes
	codeOpen := `package engine

// OPEN(SVY-R7)
func OpenSurvey() {}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(codeOpen), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected OPEN(SVY-R7) to pass, but failed; output:\n%s", out)
	}

	// Part 2: ruled survey item fails
	codeRuled := `package engine

// OPEN(SVY-R4a)
func RuledSurvey() {}
`
	if err := os.WriteFile(xPath, []byte(codeRuled), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}
	out = captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure for ruled SVY-R4a, got true")
	}
	if !strings.Contains(out, "ruled") {
		t.Fatalf("expected error saying item is ruled, got:\n%s", out)
	}
}

// 16. // OPEN(ABC-X01) -> fails, and the error says markers must name a KIM- or SVY- item.
func TestFences_Case16_MarkerInvalidPrefix(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

// OPEN(ABC-X01)
func BadPrefix() {}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure for ABC-X01, got true")
	}
	if !strings.Contains(out, "markers must name a KIM- or SVY- item") {
		t.Fatalf("expected error saying markers must name a KIM- or SVY- item, got:\n%s", out)
	}
}

// 17. // it with an "OPEN(KIM-...)" comment -> passes (not a marker).
func TestFences_Case17_MarkerPlaceholderIgnored(t *testing.T) {
	repo := setupFixtureRepo(t)
	code := `package engine

// it with an "OPEN(KIM-...)" comment
func DocExample() {}
`
	xPath := filepath.Join(repo, "pkg", "engine", "x.go")
	if err := os.WriteFile(xPath, []byte(code), 0644); err != nil {
		t.Fatalf("write x.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected placeholder OPEN(KIM-...) to pass, but failed; output:\n%s", out)
	}
}

// 18. Two violations in different files -> both are reported, in a stable order (file name, then line). The summary counts 2.
func TestFences_Case18_TwoViolationsInDifferentFilesStableOrderAndCount(t *testing.T) {
	repo := setupFixtureRepo(t)
	aCode := `package engine

var _ = "Steel Rain"
`
	bCode := `package engine

var _ = "Chainbreaker Phalanx"
`
	if err := os.WriteFile(filepath.Join(repo, "pkg", "engine", "a.go"), []byte(aCode), 0644); err != nil {
		t.Fatalf("write a.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repo, "pkg", "engine", "b.go"), []byte(bCode), 0644); err != nil {
		t.Fatalf("write b.go: %v", err)
	}

	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure, got true")
	}

	idxA := strings.Index(out, "a.go:3")
	idxB := strings.Index(out, "b.go:3")
	if idxA == -1 || idxB == -1 {
		t.Fatalf("expected both a.go:3 and b.go:3 in output, got:\n%s", out)
	}
	if idxA > idxB {
		t.Fatalf("expected a.go before b.go, got:\n%s", out)
	}
	if !strings.Contains(out, "2 fence violation(s) found") && !strings.Contains(out, "2 violation") {
		t.Fatalf("expected summary count 2 in output, got:\n%s", out)
	}
}

// 19. data/cards/ is missing -> Lint returns a non-nil error, not a pass.
func TestFences_Case19_MissingCardsDirectoryError(t *testing.T) {
	repo := setupFixtureRepo(t)
	cardsDir := filepath.Join(repo, "data", "cards")
	if err := os.RemoveAll(cardsDir); err != nil {
		t.Fatalf("remove cards dir: %v", err)
	}

	ok, err := fences.Lint(repo, nil)
	if err == nil {
		t.Fatalf("expected non-nil error when data/cards is missing, got nil (ok=%v)", ok)
	}
	if !strings.Contains(err.Error(), "cards") {
		t.Fatalf("expected error mentioning cards, got: %v", err)
	}
	if ok {
		t.Fatalf("expected ok=false when error occurs")
	}
}

// 20. The real repository (repoRoot = ../../../../, as in rules_test.go) -> passes. This pins that today's engine is clean once the Scratch Company exemption applies.
func TestFences_Case20_RealRepositoryClean(t *testing.T) {
	repoRoot, err := filepath.Abs("../../../../")
	if err != nil {
		t.Fatalf("failed to resolve repo root: %v", err)
	}

	ok, err := fences.Lint(repoRoot, nil)
	if err != nil {
		t.Fatalf("unexpected error during fences lint on real repo: %v", err)
	}
	if !ok {
		t.Fatalf("expected real repo to pass fences check, but failed")
	}
}

func writeEngineFile(t *testing.T, repo, rel, code string) {
	t.Helper()
	p := filepath.Join(repo, "pkg", "engine", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(p, []byte(code), 0644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func lintFixture(t *testing.T, repo string) (bool, error, string) {
	t.Helper()
	var ok bool
	var err error
	out := captureOutput(func() {
		ok, err = fences.Lint(repo, nil)
	})
	return ok, err, out
}

// 21. A card name in pkg/engine/ability/z.go -> fails, naming ability/z.go:<line>.
func TestFences_Case21_AbilityPackageInScope(t *testing.T) {
	repo := setupFixtureRepo(t)
	writeEngineFile(t, repo, "ability/z.go", "package ability\n\n// Steel Rain\nvar _ = 1\n")
	ok, err, out := lintFixture(t, repo)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure, got true")
	}
	if !strings.Contains(out, "[ERROR] pkg/engine/ability/z.go:3") {
		t.Fatalf("expected [ERROR] pkg/engine/ability/z.go:3, got:\n%s", out)
	}
}

// 22. A card name in a new subfolder pkg/engine/foo/w.go -> fails.
func TestFences_Case22_NewSubfolderInScope(t *testing.T) {
	repo := setupFixtureRepo(t)
	writeEngineFile(t, repo, "foo/w.go", "package foo\n\nvar _ = \"Steel Rain\"\n")
	ok, err, out := lintFixture(t, repo)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok || !strings.Contains(out, "foo/w.go:3") {
		t.Fatalf("expected failure naming foo/w.go:3 (ok=%v), got:\n%s", ok, out)
	}
}

// 23. Cards subtree files and test files at any depth -> pass.
func TestFences_Case23_CardsSubtreeAndTestsExempt(t *testing.T) {
	repo := setupFixtureRepo(t)
	writeEngineFile(t, repo, "cards/sub/w.go", "package sub\n\nvar _ = \"Steel Rain\"\n")
	writeEngineFile(t, repo, "ability/z_test.go", "package ability\n\nvar _ = \"Steel Rain\"\n")
	ok, err, out := lintFixture(t, repo)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected pass, got:\n%s", out)
	}
}

// 24. Missing matrix or survey -> Lint errors, naming the file (for the survey: the survey folder).
func TestFences_Case24_MissingDocsError(t *testing.T) {
	for _, rel := range []string{
		filepath.Join("docs", "frd", "keyword_interaction_matrix.md"),
		filepath.Join("docs", "design", "survey", "m2_starter_set_ability_survey.md"),
	} {
		repo := setupFixtureRepo(t)
		if err := os.Remove(filepath.Join(repo, rel)); err != nil {
			t.Fatalf("remove %s: %v", rel, err)
		}
		ok, err, _ := lintFixture(t, repo)
		if err == nil {
			t.Fatalf("missing %s: expected error, got nil (ok=%v)", rel, ok)
		}
		if ok {
			t.Fatalf("missing %s: expected ok=false", rel)
		}
		want := filepath.Base(rel)
		if strings.Contains(rel, "survey") {
			want = "docs/design/survey"
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("missing %s: error %q should contain %q", rel, err, want)
		}
	}
}

// 25. Violations in x.go and ability/z.go -> both reported, sorted by path.
func TestFences_Case25_SortedByRelativePath(t *testing.T) {
	repo := setupFixtureRepo(t)
	writeEngineFile(t, repo, "x.go", "package engine\n\nvar _ = \"Steel Rain\"\n")
	writeEngineFile(t, repo, "ability/z.go", "package ability\n\nvar _ = \"Steel Rain\"\n")
	ok, err, out := lintFixture(t, repo)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure")
	}
	iz, ix := strings.Index(out, "ability/z.go:3"), strings.Index(out, "x.go:3")
	if iz == -1 || ix == -1 || iz > ix {
		t.Fatalf("expected ability/z.go:3 before x.go:3, got:\n%s", out)
	}
}

// writePkgFile writes a file at a repo-relative path, for files outside pkg/engine.
func writePkgFile(t *testing.T, repo, rel, code string) {
	t.Helper()
	p := filepath.Join(repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(p, []byte(code), 0644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

const steelRainSrc = "package x\n\nvar _ = \"Steel Rain\"\n"

func expectFail(t *testing.T, repo string) string {
	t.Helper()
	ok, err, out := lintFixture(t, repo)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure, got true:\n%s", out)
	}
	return out
}

func expectPass(t *testing.T, repo string) string {
	t.Helper()
	ok, err, out := lintFixture(t, repo)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Fatalf("expected pass, got:\n%s", out)
	}
	return out
}

// 26. A card name in pkg/sim/x.go -> fails with exactly one error line.
func TestFences_Case26_PkgSimInScope(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/sim/x.go", steelRainSrc)
	out := expectFail(t, repo)
	want := `[ERROR] pkg/sim/x.go:3: contains card name "Steel Rain"`
	if !strings.Contains(out, want) || strings.Count(out, "[ERROR]") != 1 {
		t.Fatalf("expected exactly one %s, got:\n%s", want, out)
	}
}

// 27. A card name in pkg/engine/sim/x.go -> fails.
func TestFences_Case27_EngineSimInScope(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/sim/x.go", steelRainSrc)
	out := expectFail(t, repo)
	if !strings.Contains(out, "pkg/engine/sim/x.go:3") {
		t.Fatalf("expected pkg/engine/sim/x.go:3, got:\n%s", out)
	}
}

// 28. A card name in a new package pkg/foo/bar/w.go -> fails.
func TestFences_Case28_NewPackageInScope(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/foo/bar/w.go", steelRainSrc)
	out := expectFail(t, repo)
	if !strings.Contains(out, "pkg/foo/bar/w.go:3") {
		t.Fatalf("expected pkg/foo/bar/w.go:3, got:\n%s", out)
	}
}

// 29. Toolchain, cards subtree and test files stay exempt.
func TestFences_Case29_ExemptPaths(t *testing.T) {
	repo := setupFixtureRepo(t)
	for _, rel := range []string{
		"pkg/toolchain/lint/t.go",
		"pkg/engine/cards/y.go",
		"pkg/engine/cards/sub/w.go",
		"pkg/sim/x_test.go",
	} {
		writePkgFile(t, repo, rel, steelRainSrc)
	}
	expectPass(t, repo)
}

// 30. An invalid marker in pkg/view/v.go -> fails.
func TestFences_Case30_MarkerInPkgView(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/view/v.go", "package view\n\n// OPEN(KIM-Z99)\n")
	out := expectFail(t, repo)
	if !strings.Contains(out, "pkg/view/v.go:3") || !strings.Contains(out, "not in the matrix") {
		t.Fatalf("expected pkg/view/v.go:3 not in the matrix, got:\n%s", out)
	}
}

// 31. Violations in pkg/sim/y.go and pkg/engine/x.go -> sorted, counted 2.
func TestFences_Case31_SortedAcrossPackages(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/sim/y.go", steelRainSrc)
	writePkgFile(t, repo, "pkg/engine/x.go", steelRainSrc)
	out := expectFail(t, repo)
	ie, is := strings.Index(out, "pkg/engine/x.go:3"), strings.Index(out, "pkg/sim/y.go:3")
	if ie == -1 || is == -1 || ie > is {
		t.Fatalf("expected pkg/engine/x.go:3 before pkg/sim/y.go:3, got:\n%s", out)
	}
	if !strings.Contains(out, "2 fence violation(s)") {
		t.Fatalf("expected count of 2, got:\n%s", out)
	}
}

// 32. A disallowed import is reported at the import's line.
func TestFences_Case32_DisallowedImport(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/sim/x.go", "package sim\n\nimport (\n\t\"fmt\"\n\t\"animus-mundi/pkg/eventlog\"\n)\n\nvar _ = fmt.Sprint\n")
	out := expectFail(t, repo)
	want := "pkg/sim/x.go:5: imports animus-mundi/pkg/eventlog; pkg/sim may import only pkg/engine"
	if !strings.Contains(out, "[ERROR] "+want) {
		t.Fatalf("expected %q, got:\n%s", want, out)
	}
}

// 33. Two import violations, including the import-nothing wording.
func TestFences_Case33_TwoImportViolations(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/eventlog/x.go", "package eventlog\n\nimport _ \"animus-mundi/pkg/view\"\n")
	writePkgFile(t, repo, "pkg/engine/ability/x.go", "package ability\n\nimport _ \"animus-mundi/pkg/engine\"\n")
	out := expectFail(t, repo)
	if strings.Count(out, "[ERROR]") != 2 {
		t.Fatalf("expected two errors, got:\n%s", out)
	}
	if !strings.Contains(out, "pkg/eventlog/x.go:3: imports animus-mundi/pkg/view; pkg/eventlog may import only pkg/engine") {
		t.Fatalf("missing eventlog error, got:\n%s", out)
	}
	if !strings.Contains(out, "pkg/engine/ability/x.go:3: imports animus-mundi/pkg/engine; pkg/engine/ability may import nothing from this module") {
		t.Fatalf("missing ability error, got:\n%s", out)
	}
}

// 34. Allowed imports, test files and packages outside the table pass.
func TestFences_Case34_AllowedImportsPass(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/view/x.go", "package view\n\nimport (\n\t\"fmt\"\n\t\"animus-mundi/pkg/engine\"\n\t\"animus-mundi/pkg/eventlog\"\n)\n\nvar _, _, _ = fmt.Sprint, engine.Clean, eventlog.X\n")
	writePkgFile(t, repo, "pkg/engine/cards/x.go", "package cards\n\nimport _ \"animus-mundi/pkg/engine/ability\"\n")
	writePkgFile(t, repo, "pkg/sim/x_test.go", "package sim\n\nimport _ \"animus-mundi/pkg/view\"\n")
	writePkgFile(t, repo, "pkg/foo/x.go", "package foo\n\nimport _ \"animus-mundi/pkg/sim\"\n")
	expectPass(t, repo)
}

// 35. A malformed import block is reported, not returned as an error.
func TestFences_Case35_UnreadableImports(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/sim/bad.go", "package sim\n\nimport (\n\t\"fmt\n)\n")
	out := expectFail(t, repo)
	if strings.Count(out, "[ERROR] pkg/sim/bad.go:") != 1 || !strings.Contains(out, "cannot read imports") {
		t.Fatalf("expected one cannot-read-imports error, got:\n%s", out)
	}
}

// 36. The PASS line names the new scope.
func TestFences_Case36_PassLine(t *testing.T) {
	repo := setupFixtureRepo(t)
	out := expectPass(t, repo)
	want := "  [PASS] Package code is free of card names, invalid markers, disallowed imports and type aliases."
	if !strings.Contains(out, want+"\n") {
		t.Fatalf("expected %q, got:\n%s", want, out)
	}
}

// 38. An unreadable import block is reported without repeating the absolute path.
func TestFences_Case38_UnreadableImportsMessage(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/sim/bad.go", "package sim\n\nimport (\n\t\"fmt\n)\n")
	out := expectFail(t, repo)
	want := "  [ERROR] pkg/sim/bad.go:4: cannot read imports: string literal not terminated"
	found := false
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimRight(line, "\r") == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected line %q, got:\n%s", want, out)
	}
}

// 39. pkg/engine may import its two core packages and nothing else in the module.
func TestFences_Case39_EngineImports(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/x.go", "package engine\n\nimport _ \"animus-mundi/pkg/toolchain/git\"\n")
	writePkgFile(t, repo, "pkg/engine/y.go", "package engine\n\nimport _ \"animus-mundi/pkg/sim\"\n")
	writePkgFile(t, repo, "pkg/engine/z.go", "package engine\n\nimport (\n\t_ \"animus-mundi/pkg/engine/ability\"\n\t_ \"animus-mundi/pkg/engine/cards\"\n)\n")
	out := expectFail(t, repo)
	if strings.Count(out, "[ERROR]") != 2 {
		t.Fatalf("expected two errors, got:\n%s", out)
	}
	rule := "pkg/engine may import only pkg/engine/ability, pkg/engine/cards"
	for _, want := range []string{
		"pkg/engine/x.go:3: imports animus-mundi/pkg/toolchain/git; " + rule,
		"pkg/engine/y.go:3: imports animus-mundi/pkg/sim; " + rule,
	} {
		if !strings.Contains(out, "[ERROR] "+want) {
			t.Fatalf("expected %q, got:\n%s", want, out)
		}
	}
}

// 40. pkg/sim may import pkg/engine and nothing else in the module (T-0190).
func TestFences_Case40_SimImportsOnlyEngine(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/sim/x.go", "package sim\n\nimport _ \"animus-mundi/pkg/engine/ability\"\n")
	out := expectFail(t, repo)
	want := "pkg/sim/x.go:3: imports animus-mundi/pkg/engine/ability; pkg/sim may import only pkg/engine"
	if !strings.Contains(out, "[ERROR] "+want) {
		t.Fatalf("expected %q, got:\n%s", want, out)
	}
}

// Reads covers Go files under pkg/, cmd/ and tools/, plus the data inputs (directive #172).
func TestReads(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"pkg/sim/x.go", true},
		{"pkg/engine/x.go", true},
		{"pkg/engine/cards/animus.go", true},
		{"pkg/foo/bar/x.go", true},
		{"pkg/sim/x_test.go", true},
		{"data/cards/units.csv", true},
		{"docs/frd/keyword_interaction_matrix.md", true},
		{"docs/design/survey/m2_starter_set_ability_survey.md", true},
		{"docs/design/survey/m3_x.md", true},
		{"docs/design/m2_starter_set_ability_survey.md", false},
		{"docs/design/outcomes/x.md", false},
		{"docs/design/survey/sub/x.md", false},
		{"docs/design/survey/x.txt", false},
		{"pkg/toolchain/linter/fences/fences.go", true},
		{"cmd/cardtown/main.go", true},
		{"tools/importer/main.go", true},
		{"scripts/x.go", false},
		{"pkg/sim/readme.md", false},
		{"data/decks/x.txt", false},
	}
	for _, c := range cases {
		if got := fences.Reads(c.path); got != c.want {
			t.Errorf("fences.Reads(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

const surveyM2Path = "docs/design/survey/m2_starter_set_ability_survey.md"

// writeMarkerFile writes pkg/engine/x.go holding one OPEN(...) marker.
func writeMarkerFile(t *testing.T, repo, id string) {
	t.Helper()
	writeEngineFile(t, repo, "x.go", "package engine\n\n// OPEN("+id+")\nfunc Marked() {}\n")
}

const surveyM3Content = `# M3 Survey

## 4. Ruling Questions

| ID | Question | Cards | Status |
| :--- | :--- | :--- | :--- |
| **R60** | Open question | Future Card | Open |
| **R61** | Ruled question | Future Card | **Ruled: yes.** |
`

// 48. A second survey m3_x.md with R60 open and R61 ruled -> OPEN(SVY-R60) and the first survey's OPEN(SVY-R7) pass,
// OPEN(SVY-R61) fails as ruled, OPEN(SVY-R62) fails as not in the survey.
func TestFences_Case48_SecondSurvey(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "docs/design/survey/m3_x.md", surveyM3Content)
	for _, id := range []string{"SVY-R60", "SVY-R7"} {
		writeMarkerFile(t, repo, id)
		ok, err, out := lintFixture(t, repo)
		if err != nil || !ok {
			t.Fatalf("OPEN(%s): expected pass, got ok=%v err=%v:\n%s", id, ok, err, out)
		}
	}
	writeMarkerFile(t, repo, "SVY-R61")
	ok, err, out := lintFixture(t, repo)
	if err != nil || ok || !strings.Contains(out, "ruled") {
		t.Fatalf("OPEN(SVY-R61): expected a ruled failure, got ok=%v err=%v:\n%s", ok, err, out)
	}
	writeMarkerFile(t, repo, "SVY-R62")
	ok, err, out = lintFixture(t, repo)
	if err != nil || ok || !strings.Contains(out, "not in the survey") {
		t.Fatalf("OPEN(SVY-R62): expected a not-in-the-survey failure, got ok=%v err=%v:\n%s", ok, err, out)
	}
}

// 49. R7 in both surveys -> one violation at the later row, naming both files and lines.
func TestFences_Case49_DuplicateAcrossSurveys(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "docs/design/survey/m3_x.md", `# M3 Survey

## 4. Ruling Questions

| ID | Question | Cards | Status |
| :--- | :--- | :--- | :--- |
| **R7** | Again | Future Card | Open |
`)
	ok, err, out := lintFixture(t, repo)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure")
	}
	want := "[ERROR] docs/design/survey/m3_x.md:7: SVY-R7 is already defined at " + surveyM2Path + ":8"
	if strings.Count(out, "[ERROR]") != 1 || !strings.Contains(out, want) {
		t.Fatalf("expected exactly one violation %q, got:\n%s", want, out)
	}
}

// 50. The same ID twice in one survey -> fails, naming both lines.
func TestFences_Case50_DuplicateInOneSurvey(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, surveyM2Path, `# Ability Survey

## 4. Ruling Questions

| ID | Question | Cards | Status |
| :--- | :--- | :--- | :--- |
| **R4a** | Repeated targets | Steel Rain | **Ruled: yes.** |
| **R7** | Open question | Future Card | Open |
| **R7** | Open again | Future Card | Open |
`)
	ok, err, out := lintFixture(t, repo)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ok {
		t.Fatalf("expected failure")
	}
	want := "[ERROR] " + surveyM2Path + ":9: SVY-R7 is already defined at " + surveyM2Path + ":8"
	if strings.Count(out, "[ERROR]") != 1 || !strings.Contains(out, want) {
		t.Fatalf("expected exactly one violation %q, got:\n%s", want, out)
	}
}

// 51. A write-up with a table but no Ruling Questions section, a .txt file and an .md in a subfolder -> no IDs from them.
func TestFences_Case51_OnlySurveyMarkdownCounts(t *testing.T) {
	repo := setupFixtureRepo(t)
	table := func(id string) string {
		return "| ID | Question | Cards | Status |\n| :--- | :--- | :--- | :--- |\n| **" + id + "** | Q | C | Open |\n"
	}
	writePkgFile(t, repo, "docs/design/survey/m2_writeup.md", "# Write-up\n\n## 4. For M3\n\n"+table("R70"))
	writePkgFile(t, repo, "docs/design/survey/notes.txt", "## 4. Ruling Questions\n\n"+table("R71"))
	writePkgFile(t, repo, "docs/design/survey/sub/y.md", "## 4. Ruling Questions\n\n"+table("R72"))
	for _, id := range []string{"SVY-R70", "SVY-R71", "SVY-R72"} {
		writeMarkerFile(t, repo, id)
		ok, err, out := lintFixture(t, repo)
		if err != nil || ok {
			t.Fatalf("OPEN(%s): expected a violation, got ok=%v err=%v", id, ok, err)
		}
		if strings.Count(out, "[ERROR]") != 1 || !strings.Contains(out, "not in the survey") {
			t.Fatalf("OPEN(%s): expected one not-in-the-survey violation, got:\n%s", id, out)
		}
	}
}

// 52. The survey folder removed, or holding only a write-up -> an error naming docs/design/survey.
func TestFences_Case52_NoSurveyIsAnError(t *testing.T) {
	repo := setupFixtureRepo(t)
	if err := os.RemoveAll(filepath.Join(repo, "docs", "design", "survey")); err != nil {
		t.Fatalf("remove folder: %v", err)
	}
	ok, err, _ := lintFixture(t, repo)
	if err == nil || ok || !strings.Contains(err.Error(), "docs/design/survey") {
		t.Fatalf("folder removed: expected an error naming docs/design/survey, got ok=%v err=%v", ok, err)
	}

	repo = setupFixtureRepo(t)
	if err := os.Remove(filepath.Join(repo, filepath.FromSlash(surveyM2Path))); err != nil {
		t.Fatalf("remove survey: %v", err)
	}
	writePkgFile(t, repo, "docs/design/survey/m2_writeup.md", "# Write-up\n\n## 4. For M3\n\ntext\n")
	ok, err, _ = lintFixture(t, repo)
	if err == nil || ok || !strings.Contains(err.Error(), "docs/design/survey") {
		t.Fatalf("write-up only: expected an error naming docs/design/survey, got ok=%v err=%v", ok, err)
	}
}

// 53. pkg/engine/enginetest may import pkg/engine, pkg/engine/ability and pkg/engine/internal/access (T-0366 case 8; regression guard: passes before the table entry because unlisted packages are unchecked).
func TestFences_Case53_EnginetestAllowedImports(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/enginetest/x.go", "package enginetest\n\nimport (\n\t_ \"animus-mundi/pkg/engine\"\n\t_ \"animus-mundi/pkg/engine/ability\"\n\t_ \"animus-mundi/pkg/engine/internal/access\"\n)\n")
	expectPass(t, repo)
}

// 54. pkg/engine/enginetest importing animus-mundi/pkg/sim fails with its allowed-imports list (T-0366 case 9).
func TestFences_Case54_EnginetestDisallowedImport(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/enginetest/x.go", "package enginetest\n\nimport _ \"animus-mundi/pkg/sim\"\n")
	out := expectFail(t, repo)
	want := "imports animus-mundi/pkg/sim; pkg/engine/enginetest may import only pkg/engine, pkg/engine/ability, pkg/engine/internal/access"
	if strings.Count(out, "[ERROR]") != 1 || !strings.Contains(out, want) {
		t.Fatalf("expected one error containing %q, got:\n%s", want, out)
	}
}

// 55. A non-test pkg/sim/x.go importing animus-mundi/pkg/engine/enginetest fails (T-0366 case 10; regression guard).
func TestFences_Case55_SimCannotImportEnginetest(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/sim/x.go", "package sim\n\nimport _ \"animus-mundi/pkg/engine/enginetest\"\n")
	out := expectFail(t, repo)
	want := "pkg/sim/x.go:3: imports animus-mundi/pkg/engine/enginetest; pkg/sim may import only pkg/engine"
	if strings.Count(out, "[ERROR]") != 1 || !strings.Contains(out, "[ERROR] "+want) {
		t.Fatalf("expected one error %q, got:\n%s", want, out)
	}
}

// 56. pkg/engine may import animus-mundi/pkg/engine/internal/access (T-0366 case 11).
func TestFences_Case56_EngineMayImportInternalAccess(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/x.go", "package engine\n\nimport _ \"animus-mundi/pkg/engine/internal/access\"\n")
	expectPass(t, repo)
}

// 57. pkg/engine importing animus-mundi/pkg/sim still fails (T-0366 case 12; regression guard: pkg/engine gains only internal/access).
func TestFences_Case57_EngineCannotImportSim(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/x.go", "package engine\n\nimport _ \"animus-mundi/pkg/sim\"\n")
	out := expectFail(t, repo)
	if strings.Count(out, "[ERROR]") != 1 || !strings.Contains(out, "pkg/engine/x.go:3: imports animus-mundi/pkg/sim; pkg/engine may import only ") {
		t.Fatalf("expected one disallowed-import error on pkg/engine/x.go:3, got:\n%s", out)
	}
}

// 58. pkg/engine/internal/access may import nothing from this module (T-0366 case 13).
func TestFences_Case58_InternalAccessImportsNothing(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/internal/access/x.go", "package access\n\nimport _ \"animus-mundi/pkg/engine/ability\"\n")
	out := expectFail(t, repo)
	want := "pkg/engine/internal/access/x.go:3: imports animus-mundi/pkg/engine/ability; pkg/engine/internal/access may import nothing from this module"
	if strings.Count(out, "[ERROR]") != 1 || !strings.Contains(out, "[ERROR] "+want) {
		t.Fatalf("expected one error %q, got:\n%s", want, out)
	}
}

// 59. Non-test files in pkg/engine/ruletests and pkg/engine/cardtests may import nothing from this module (T-0366 case 14).
func TestFences_Case59_TestPackagesNonTestFilesImportNothing(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/ruletests/doc.go", "package ruletests\n\nimport _ \"animus-mundi/pkg/engine\"\n")
	writePkgFile(t, repo, "pkg/engine/cardtests/doc.go", "package cardtests\n\nimport _ \"animus-mundi/pkg/engine\"\n")
	out := expectFail(t, repo)
	if strings.Count(out, "[ERROR]") != 2 {
		t.Fatalf("expected two errors, got:\n%s", out)
	}
	for _, want := range []string{
		"pkg/engine/cardtests/doc.go:3: imports animus-mundi/pkg/engine; pkg/engine/cardtests may import nothing from this module",
		"pkg/engine/ruletests/doc.go:3: imports animus-mundi/pkg/engine; pkg/engine/ruletests may import nothing from this module",
	} {
		if !strings.Contains(out, "[ERROR] "+want) {
			t.Fatalf("expected %q, got:\n%s", want, out)
		}
	}
}

// 60. Test files in pkg/engine/ruletests and pkg/engine/cardtests are not import-checked (T-0366 case 15; regression guard).
func TestFences_Case60_TestFilesInNewPackagesNotImportChecked(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/ruletests/x_test.go", "package ruletests\n\nimport (\n\t_ \"animus-mundi/pkg/engine\"\n\t_ \"animus-mundi/pkg/engine/enginetest\"\n)\n")
	writePkgFile(t, repo, "pkg/engine/cardtests/y_test.go", "package cardtests\n\nimport (\n\t_ \"animus-mundi/pkg/engine\"\n\t_ \"animus-mundi/pkg/engine/enginetest\"\n)\n")
	expectPass(t, repo)
}

// 61. A card name in pkg/engine/enginetest/x.go fails: the card-name fence covers the harness (T-0366 case 16; regression guard).
func TestFences_Case61_CardNameFenceCoversEnginetest(t *testing.T) {
	repo := setupFixtureRepo(t)
	writePkgFile(t, repo, "pkg/engine/enginetest/x.go", steelRainSrc)
	out := expectFail(t, repo)
	want := `[ERROR] pkg/engine/enginetest/x.go:3: contains card name "Steel Rain"`
	if strings.Count(out, "[ERROR]") != 1 || !strings.Contains(out, want) {
		t.Fatalf("expected one error %q, got:\n%s", want, out)
	}
}
