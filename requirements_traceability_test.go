package videometa

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
)

// validatesTag is spelled in two halves so that script/process-check, which reads every
// test file for the tag, does not take this source line for a tag naming no requirement.
const validatesTag = "Validates" + ":"

// realFixtureMarker in docs/requirements.md marks a requirement as a public support claim,
// which only a test reading a real media fixture may validate (ADR 0012).
const realFixtureMarker = "[real-fixture]"

type traceabilityEvidence struct {
	file        string
	funcName    string
	realFixture bool
}

// Validates: REQ-API-01
func TestRequirementsDeclareEmbeddedImageMetadataNonGoal(t *testing.T) {
	c := qt.New(t)

	data, err := os.ReadFile("docs/requirements.md")
	c.Assert(err, qt.IsNil)

	text := string(data)
	c.Assert(strings.Contains(text, "embedded image metadata"), qt.IsTrue)
	c.Assert(strings.Contains(text, "EXIF/TIFF"), qt.IsTrue)
	c.Assert(strings.Contains(text, "XMP/RDF"), qt.IsTrue)
	c.Assert(strings.Contains(text, "IPTC-IIM"), qt.IsTrue)
}

// Validates: REQ-API-01, REQ-NF-04
func TestRealFixtureClaimsUseRealFixtureEvidence(t *testing.T) {
	c := qt.New(t)

	claims := loadRealFixtureClaims(c)
	c.Assert(claims, qt.Not(qt.HasLen), 0, qt.Commentf("docs/requirements.md marks no requirement %s", realFixtureMarker))

	evidence := collectAllTraceabilityEvidence(c)
	var offenders []string
	for _, requirement := range claims {
		hasRealFixtureEvidence := false
		for _, e := range evidence[requirement] {
			if e.realFixture {
				hasRealFixtureEvidence = true
				break
			}
		}
		if !hasRealFixtureEvidence {
			offenders = append(offenders, requirement)
		}
	}

	c.Assert(offenders, qt.HasLen, 0, qt.Commentf("%s requirements without a validating test on a real fixture:\n%s", realFixtureMarker, strings.Join(offenders, "\n")))
}

// loadRealFixtureClaims returns the IDs of the requirements whose declaration (the list item
// starting with the bold ID, through its continuation lines) carries realFixtureMarker.
func loadRealFixtureClaims(c *qt.C) []string {
	c.Helper()

	data, err := os.ReadFile("docs/requirements.md")
	c.Assert(err, qt.IsNil)

	var claims []string
	current, block := "", ""
	flush := func() {
		if current != "" && strings.Contains(block, realFixtureMarker) {
			claims = append(claims, current)
		}
		current, block = "", ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- **REQ-") {
			flush()
			rest := strings.TrimPrefix(trimmed, "- **")
			current = rest[:strings.Index(rest, "**")]
			block = rest
			continue
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "- ") {
			flush()
			continue
		}
		block += " " + trimmed
	}
	flush()
	return claims
}

func collectAllTraceabilityEvidence(c *qt.C) map[string][]traceabilityEvidence {
	c.Helper()

	files, err := filepath.Glob("*_test.go")
	c.Assert(err, qt.IsNil)

	all := make(map[string][]traceabilityEvidence)
	for _, file := range files {
		for requirement, evidence := range collectTraceabilityEvidence(c, file) {
			all[requirement] = append(all[requirement], evidence...)
		}
	}
	return all
}

func collectTraceabilityEvidence(c *qt.C, file string) map[string][]traceabilityEvidence {
	c.Helper()

	data, err := os.ReadFile(file)
	c.Assert(err, qt.IsNil)

	fset := token.NewFileSet()
	parsedFile, err := parser.ParseFile(fset, file, data, parser.ParseComments)
	c.Assert(err, qt.IsNil)

	evidenceByRequirement := make(map[string][]traceabilityEvidence)
	for _, decl := range parsedFile.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Doc == nil || fn.Body == nil {
			continue
		}

		requirements := validatedRequirementsFromComment(fn.Doc.Text())
		if len(requirements) == 0 {
			continue
		}

		start := fset.Position(fn.Body.Pos()).Offset
		end := fset.Position(fn.Body.End()).Offset
		body := string(data[start:end])
		realFixture := bodyUsesRealFixture(body)

		for _, requirement := range requirements {
			evidenceByRequirement[requirement] = append(evidenceByRequirement[requirement], traceabilityEvidence{
				file:        filepath.Base(file),
				funcName:    fn.Name.Name,
				realFixture: realFixture,
			})
		}
	}

	return evidenceByRequirement
}

func bodyUsesRealFixture(body string) bool {
	markers := []string{
		"testdata/",
		"committedAppleFixture",
		"committedGoogleFixture",
		"committedSonyFixture",
		"committedGoProHero8",
		"committedGoProMax",
		"bootstrappedCanon550DFixture",
		"bootstrappedDJIInspireFixture",
		"bootstrappedDJIRoninFixture",
		"bootstrappedPanasonicFixture",
		"requireBootstrappedFixture(",
		"openBootstrappedFixture(",
		"assertFixtureAvailable(",
		"assertBootstrappedFixtureAvailable(",
	}

	for _, marker := range markers {
		if strings.Contains(body, marker) {
			return true
		}
	}
	return false
}

func validatedRequirementsFromComment(commentText string) []string {
	lines := strings.Split(commentText, "\n")
	var requirements []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, validatesTag) {
			continue
		}
		for _, requirement := range strings.Split(strings.TrimSpace(strings.TrimPrefix(line, validatesTag)), ",") {
			requirement = strings.TrimSpace(requirement)
			if requirement != "" {
				requirements = append(requirements, requirement)
			}
		}
	}
	return requirements
}
