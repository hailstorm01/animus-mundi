package fences

import (
	"fmt"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"animus-mundi/pkg/toolchain/linter/cardsheet"
	"animus-mundi/pkg/toolchain/specdoc"
)

var (
	// Exemptions maps card names that FRD 01 also defines as game objects to their FR ID.
	Exemptions = map[string]string{
		"Scratch Company": "FR-ZON-005",
	}

	markerRegex = regexp.MustCompile(`OPEN\(([A-Z]+-[A-Z]+\d+[a-z]?)\)`)
)

// modulePath is the Go module path that import rules are written against.
const modulePath = "animus-mundi"

// surveyDir is the repo-relative directory of the surveys, slash-separated. OPEN(...)
// markers may cite the items of the Ruling Questions table of any *.md directly in it.
const surveyDir = "docs/design/survey"

// allowedImports maps a package directory to the in-module import paths (relative to
// the module root) its non-test files may use. Packages not listed are not checked.
var allowedImports = map[string][]string{
	"pkg/engine":                 {"pkg/engine/ability", "pkg/engine/cards", "pkg/engine/internal/access"},
	"pkg/engine/ability":         {},
	"pkg/engine/cards":           {"pkg/engine/ability"},
	"pkg/engine/internal/access": {},
	"pkg/engine/enginetest":      {"pkg/engine", "pkg/engine/ability", "pkg/engine/internal/access"},
	"pkg/engine/ruletests":       {},
	"pkg/engine/cardtests":       {},
	"pkg/cardcheck":              {"pkg/engine", "pkg/engine/ability", "pkg/engine/cards"},
	"pkg/sim":                    {"pkg/engine"},
	"pkg/eventlog":               {"pkg/engine"},
	"pkg/view":                   {"pkg/engine", "pkg/eventlog"},
	"pkg/view/viewtest":          {"pkg/engine"},
}

// Report holds fence violations found in package code.
type Report struct {
	Violations []string
}

type violationItem struct {
	file string
	line int
	msg  string
}

type cardInfo struct {
	name  string
	words []string
}

// markerIDs holds the open and ruled items of the keyword matrix and the survey, which
// OPEN(...) markers are checked against.
type markerIDs struct {
	openMatrix, ruledMatrix, openSurvey, ruledSurvey map[string]bool
	// duplicates holds a violation for each ruling ID that a survey defines a second time.
	duplicates []violationItem
}

// Analyze scans non-test Go files under pkg/ (except pkg/engine/cards and pkg/toolchain)
// for card names and invalid markers, checks the imports of the packages in
// allowedImports (pkg/engine/cards included), and reports every type alias in the
// non-test Go files under pkg/, cmd/ and tools/ (checkAliases). It also reports each
// survey ruling ID that is defined twice.
func Analyze(repoRoot string) (*Report, error) {
	cards, err := loadCardNames(repoRoot)
	if err != nil {
		return nil, err
	}
	ids, err := readMarkerIDs(repoRoot)
	if err != nil {
		return nil, err
	}
	files, err := scannedFiles(repoRoot)
	if err != nil {
		return nil, err
	}
	items, err := scanFiles(repoRoot, files, cards, ids)
	if err != nil {
		return nil, err
	}
	items = append(items, ids.duplicates...)
	importItems, err := checkAllImports(repoRoot, files)
	if err != nil {
		return nil, err
	}
	items = append(items, importItems...)
	aliasItems, err := checkAliases(repoRoot)
	if err != nil {
		return nil, err
	}
	items = append(items, aliasItems...)

	sort.Slice(items, func(i, j int) bool {
		if items[i].file != items[j].file {
			return items[i].file < items[j].file
		}
		if items[i].line != items[j].line {
			return items[i].line < items[j].line
		}
		return items[i].msg < items[j].msg
	})

	rep := &Report{}
	for _, it := range items {
		rep.Violations = append(rep.Violations, fmt.Sprintf("%s:%d: %s", it.file, it.line, it.msg))
	}
	return rep, nil
}

// loadCardNames reads every card name in data/cards except the exempt ones, sorted by name.
func loadCardNames(repoRoot string) ([]cardInfo, error) {
	cardsDir := filepath.Join(repoRoot, cardsheet.Dir)
	info, err := os.Stat(cardsDir)
	if err != nil {
		return nil, fmt.Errorf("reading data/cards directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("data/cards is not a directory")
	}

	csvFiles, _, err := cardsheet.List(repoRoot, nil)
	if err != nil {
		return nil, err
	}

	cardNames := make(map[string]bool)
	for _, csvFile := range csvFiles {
		sheet, err := cardsheet.Open(csvFile, true)
		if err != nil {
			return nil, fmt.Errorf("opening card sheet %s: %w", filepath.Base(csvFile), err)
		}
		header, err := sheet.Header()
		var rows [][]string
		if err == nil {
			rows, err = sheet.Rows()
		}
		sheet.Close()
		if err == io.EOF {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("reading card sheet %s: %w", filepath.Base(csvFile), err)
		}
		nameCol := cardsheet.Column(header, "name")
		if nameCol == -1 {
			continue
		}
		for _, row := range rows {
			if nameCol < len(row) {
				cName := strings.TrimSpace(row[nameCol])
				if cName == "" || cName == "--" {
					continue
				}
				if _, exempt := Exemptions[cName]; exempt {
					continue
				}
				cardNames[cName] = true
			}
		}
	}

	var cards []cardInfo
	for name := range cardNames {
		words := splitWords(name)
		if len(words) > 0 {
			cards = append(cards, cardInfo{name: name, words: words})
		}
	}
	sort.Slice(cards, func(i, j int) bool {
		return cards[i].name < cards[j].name
	})
	return cards, nil
}

// readMarkerIDs reads the open and ruled items of the keyword matrix and of the Ruling
// Questions table of every survey (*.md directly in surveyDir, in name order). A ruling ID
// that a survey defines a second time is recorded in the result's duplicates. It errors
// when surveyDir cannot be read or no survey in it has a Ruling Questions section.
func readMarkerIDs(repoRoot string) (*markerIDs, error) {
	openMatrix := make(map[string]bool)
	ruledMatrix := make(map[string]bool)
	matrix, err := specdoc.ReadMatrix(repoRoot)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", specdoc.MatrixFile, err)
	}
	for _, it := range matrix {
		if it.Open {
			openMatrix[it.ID] = true
		} else {
			ruledMatrix[it.ID] = true
		}
	}

	ids := &markerIDs{openMatrix: openMatrix, ruledMatrix: ruledMatrix, openSurvey: make(map[string]bool), ruledSurvey: make(map[string]bool)}
	entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(surveyDir)))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", surveyDir, err)
	}
	defined := make(map[string]string) // survey ID -> "file:line" of its first definition
	sections := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		rel := surveyDir + "/" + e.Name()
		content, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", rel, err)
		}
		if readSurvey(rel, string(content), ids, defined) {
			sections++
		}
	}
	if sections == 0 {
		return nil, fmt.Errorf("reading %s: no survey with a Ruling Questions section", surveyDir)
	}
	return ids, nil
}

// readSurvey adds the rows of one survey's Ruling Questions table to ids, and reports
// whether the survey has that section. defined maps each ID read so far to the file and
// line of its first definition; a later definition becomes a violation in ids.duplicates
// and does not change the ID's status.
func readSurvey(rel, content string, ids *markerIDs, defined map[string]string) bool {
	found := false
	inRulingQuestions := false
	for i, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## 4. Ruling Questions") {
			inRulingQuestions = true
			found = true
			continue
		}
		if inRulingQuestions && (strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "---")) {
			inRulingQuestions = false
			continue
		}
		if !inRulingQuestions || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		cells := strings.Split(trimmed, "|")
		if len(cells) < 4 {
			continue
		}
		rawID := strings.TrimSpace(cells[1])
		cleanID := strings.Trim(rawID, "* ")
		if cleanID == "" || strings.EqualFold(cleanID, "id") || strings.HasPrefix(cleanID, ":-") {
			continue
		}
		svyID := "SVY-" + cleanID
		at := fmt.Sprintf("%s:%d", rel, i+1)
		if first, dup := defined[svyID]; dup {
			ids.duplicates = append(ids.duplicates, violationItem{
				file: rel,
				line: i + 1,
				msg:  fmt.Sprintf("%s is already defined at %s", svyID, first),
			})
			continue
		}
		defined[svyID] = at
		lastCell := strings.TrimSpace(cells[len(cells)-2])
		if strings.Contains(lastCell, "Ruled") {
			ids.ruledSurvey[svyID] = true
		} else {
			ids.openSurvey[svyID] = true
		}
	}
	return found
}

// scannedFiles lists the non-test Go files under pkg/ that the card-name and marker
// scan reads: all but pkg/engine/cards and pkg/toolchain, slash-separated.
func scannedFiles(repoRoot string) ([]string, error) {
	all, err := goFilesUnder(repoRoot, "pkg")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, rel := range all {
		if !strings.HasPrefix(rel, "pkg/engine/cards/") && !strings.HasPrefix(rel, "pkg/toolchain/") {
			files = append(files, rel)
		}
	}
	return files, nil
}

// scanFiles reports the card names and invalid OPEN(...) markers in files.
func scanFiles(repoRoot string, files []string, cards []cardInfo, ids *markerIDs) ([]violationItem, error) {
	var items []violationItem

	for _, name := range files {
		lines, err := specdoc.ReadLines(filepath.Join(repoRoot, filepath.FromSlash(name)))
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", name, err)
		}

		for idx, line := range lines {
			lineNum := idx + 1

			// Check markers
			markers := markerRegex.FindAllStringSubmatch(line, -1)
			for _, m := range markers {
				markerID := m[1]
				parts := strings.SplitN(markerID, "-", 2)
				prefix := parts[0]
				switch prefix {
				case "KIM":
					if ids.openMatrix[markerID] {
						// Open item: valid marker
					} else if ids.ruledMatrix[markerID] {
						items = append(items, violationItem{
							file: name,
							line: lineNum,
							msg:  fmt.Sprintf("OPEN(%s) is ruled and the marker should be removed", markerID),
						})
					} else {
						items = append(items, violationItem{
							file: name,
							line: lineNum,
							msg:  fmt.Sprintf("OPEN(%s) is not in the matrix", markerID),
						})
					}
				case "SVY":
					if ids.openSurvey[markerID] {
						// Open survey item: valid marker
					} else if ids.ruledSurvey[markerID] {
						items = append(items, violationItem{
							file: name,
							line: lineNum,
							msg:  fmt.Sprintf("OPEN(%s) is ruled and the marker should be removed", markerID),
						})
					} else {
						items = append(items, violationItem{
							file: name,
							line: lineNum,
							msg:  fmt.Sprintf("OPEN(%s) is not in the survey", markerID),
						})
					}
				default:
					items = append(items, violationItem{
						file: name,
						line: lineNum,
						msg:  fmt.Sprintf("OPEN(%s): markers must name a KIM- or SVY- item", markerID),
					})
				}
			}

			// Check card names
			lineWords := splitWords(line)
			if len(lineWords) > 0 {
				for _, c := range cards {
					if containsWordSequence(lineWords, c.words) {
						items = append(items, violationItem{
							file: name,
							line: lineNum,
							msg:  fmt.Sprintf("contains card name %q", c.name),
						})
					}
				}
			}
		}
	}
	return items, nil
}

// checkAllImports checks the imports of the scanned files and of pkg/engine/cards.
func checkAllImports(repoRoot string, files []string) ([]violationItem, error) {
	// Import direction also applies to the cards package, which the scan skips.
	importFiles := append([]string(nil), files...)
	cardsFiles, err := goFilesUnder(repoRoot, "pkg/engine/cards")
	if err != nil {
		return nil, err
	}
	importFiles = append(importFiles, cardsFiles...)
	var items []violationItem
	for _, name := range importFiles {
		items = append(items, checkImports(repoRoot, name)...)
	}
	return items, nil
}

// Lint runs the fences check over package code under pkg/ and prints the results.
func Lint(repoRoot string, _ []string) (bool, error) {
	fmt.Println("==========================================================")
	fmt.Println("  CARD TOWN LINTER: ENGINE ARCHITECTURE FENCES            ")
	fmt.Println("==========================================================")
	rep, err := Analyze(repoRoot)
	if err != nil {
		return false, err
	}

	if len(rep.Violations) > 0 {
		for _, v := range rep.Violations {
			fmt.Printf("  [ERROR] %s\n", v)
		}
		fmt.Printf("\n  [FAIL] %d fence violation(s) found.\n", len(rep.Violations))
		fmt.Println("==========================================================")
		return false, nil
	}

	fmt.Println("  [PASS] Package code is free of card names, invalid markers, disallowed imports and type aliases.")
	fmt.Println("==========================================================")
	return true, nil
}

// Reads reports whether a change to path (repo-relative, slash-separated and lower-cased)
// can affect the fences: any Go file under aliasRoots (the alias check reads them all),
// a card sheet, the keyword matrix or a survey (a *.md directly in surveyDir).
func Reads(path string) bool {
	if strings.HasSuffix(path, ".go") {
		for _, root := range aliasRoots {
			if strings.HasPrefix(path, root+"/") {
				return true
			}
		}
		return false
	}
	if rest, ok := strings.CutPrefix(path, strings.ToLower(surveyDir)+"/"); ok && strings.HasSuffix(rest, ".md") && !strings.Contains(rest, "/") {
		return true
	}
	return (strings.HasPrefix(path, strings.ToLower(cardsheet.Dir)+"/") && strings.HasSuffix(path, ".csv")) ||
		path == strings.ToLower(specdoc.FRDDir+"/"+specdoc.MatrixFile)
}

// goFilesUnder lists non-test Go files under a repo-relative directory, slash-separated.
func goFilesUnder(repoRoot, relDir string) ([]string, error) {
	root := filepath.Join(repoRoot, filepath.FromSlash(relDir))
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil, nil
	}
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", relDir, err)
	}
	return out, nil
}

// checkImports reports imports in a table-listed package's file that leave its allowed set.
func checkImports(repoRoot, rel string) []violationItem {
	pkgPath := rel[:strings.LastIndex(rel, "/")]
	allowed, listed := allowedImports[pkgPath]
	if !listed {
		return nil
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(repoRoot, filepath.FromSlash(rel)), nil, parser.ImportsOnly)
	if err != nil {
		line := 1
		if el, ok := err.(scanner.ErrorList); ok && len(el) > 0 {
			line = el[0].Pos.Line
			return []violationItem{{file: rel, line: line, msg: "cannot read imports: " + el[0].Msg}}
		}
		return []violationItem{{file: rel, line: line, msg: fmt.Sprintf("cannot read imports: %v", err)}}
	}
	var items []violationItem
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if path != modulePath && !strings.HasPrefix(path, modulePath+"/") {
			continue
		}
		inModule := strings.TrimPrefix(strings.TrimPrefix(path, modulePath), "/")
		ok := false
		for _, a := range allowed {
			if inModule == a {
				ok = true
				break
			}
		}
		if ok {
			continue
		}
		rule := "may import nothing from this module"
		if len(allowed) > 0 {
			rule = "may import only " + strings.Join(allowed, ", ")
		}
		items = append(items, violationItem{
			file: rel,
			line: fset.Position(spec.Pos()).Line,
			msg:  fmt.Sprintf("imports %s; %s %s", path, pkgPath, rule),
		})
	}
	return items
}

func splitWords(s string) []string {
	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		b.WriteRune(runes[i])
		if i+1 < len(runes) {
			r1 := runes[i]
			r2 := runes[i+1]
			isLowerUpper := unicode.IsLower(r1) && unicode.IsUpper(r2)
			isLetterDigit := (unicode.IsLetter(r1) && unicode.IsDigit(r2)) || (unicode.IsDigit(r1) && unicode.IsLetter(r2))
			if isLowerUpper || isLetterDigit {
				b.WriteRune(' ')
			}
		}
	}
	expanded := strings.ToLower(b.String())
	expanded = strings.ReplaceAll(expanded, "'", "")
	expanded = strings.ReplaceAll(expanded, "’", "")
	return strings.FieldsFunc(expanded, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func containsWordSequence(haystack, needle []string) bool {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return false
	}
	for i := 0; i <= len(haystack)-len(needle); i++ {
		match := true
		for j := 0; j < len(needle); j++ {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
