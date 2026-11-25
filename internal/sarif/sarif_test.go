package sarif

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testLimit = 1 << 20

func loadFixture(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func parseFixture(t *testing.T, name string) Log {
	t.Helper()
	lg, err := Parse(bytes.NewReader(loadFixture(t, name)), testLimit)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	return lg
}

func TestParseWhacFixture(t *testing.T) {
	lg := parseFixture(t, "whac-secret.sarif")
	if lg.Version != Version || len(lg.Runs) != 1 {
		t.Fatalf("version=%q runs=%d", lg.Version, len(lg.Runs))
	}
	run := lg.Runs[0]
	if run.Tool.Driver.Name != "whac" || len(run.Tool.Driver.Rules) == 0 {
		t.Fatalf("driver = %+v", run.Tool.Driver.Name)
	}
	if len(run.Results) != 1 {
		t.Fatalf("results = %d, want 1", len(run.Results))
	}
	res := run.Results[0]
	if res.RuleID != "AWS_ACCESS_KEY_ID" || res.Level != LevelError {
		t.Fatalf("result = %+v", res)
	}
	if !strings.Contains(res.Message.Text, "****") {
		t.Fatalf("message must stay redacted: %q", res.Message.Text)
	}
	loc := res.Locations[0].PhysicalLocation
	if loc.ArtifactLocation.URI != "content.md" || loc.Region.StartLine != 3 {
		t.Fatalf("location = %+v", loc)
	}
	if len(res.PartialFingerprints) == 0 {
		t.Fatal("partial fingerprints must survive the parse")
	}
}

func TestParseLexiscopeFixture(t *testing.T) {
	lg := parseFixture(t, "lexiscope-style.sarif")
	run := lg.Runs[0]
	if run.Tool.Driver.Name != "lexiscope" {
		t.Fatalf("driver = %q", run.Tool.Driver.Name)
	}
	ids := map[string]bool{}
	for _, r := range run.Results {
		ids[r.RuleID] = true
	}
	if !ids["STE-100-03"] || !ids["STE-100-04"] {
		t.Fatalf("rule ids = %v", ids)
	}
	c := lg.Count()
	if c.Error != 1 || c.Warning != 2 || c.Total() != 3 {
		t.Fatalf("counts = %+v", c)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name  string
		input string
		limit int64
		want  error
	}{
		{"empty", "", testLimit, ErrInvalid},
		{"spaces", "  \n", testLimit, ErrInvalid},
		{"syntax", "{", testLimit, ErrInvalid},
		{"type", `{"version":2}`, testLimit, ErrInvalid},
		{"null", "null", testLimit, ErrVersion},
		{"old version", `{"version":"2.0.0","runs":[]}`, testLimit, ErrVersion},
		{"too large", `{"version":"2.1.0","runs":[]}`, 10, ErrTooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tc.input), tc.limit)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestParseExactLimit(t *testing.T) {
	in := `{"version":"2.1.0","runs":[]}`
	if _, err := Parse(strings.NewReader(in), int64(len(in))); err != nil {
		t.Fatalf("input at the limit must parse: %v", err)
	}
}

func TestParseToleratesUnknownFields(t *testing.T) {
	in := `{"version":"2.1.0","x":1,"runs":[{"tool":{"driver":{"name":"t","y":[]}},` +
		`"results":[{"ruleId":"R","z":{"a":1},"message":{"text":"m","arguments":[]}}]}]}`
	lg, err := Parse(strings.NewReader(in), testLimit)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if lg.Runs[0].Results[0].RuleID != "R" {
		t.Fatalf("log = %+v", lg)
	}
}

func TestMerge(t *testing.T) {
	whac := parseFixture(t, "whac-secret.sarif")
	lex := parseFixture(t, "lexiscope-style.sarif")
	empty := Log{Version: Version, Runs: []Run{{Tool: Tool{Driver: Driver{Name: "e"}}}}}
	out := Merge(whac, lex, empty)
	if out.Version != Version || out.Schema != Schema {
		t.Fatalf("header = %q %q", out.Version, out.Schema)
	}
	if len(out.Runs) != 3 {
		t.Fatalf("runs = %d, want 3", len(out.Runs))
	}
	if out.Runs[2].Results == nil {
		t.Fatal("merge must set an empty results array")
	}
	if c := out.Count(); c.Total() != 4 {
		t.Fatalf("counts = %+v", c)
	}
	data, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"$schema"`, `"version":"2.1.0"`, `"ruleId"`, `"physicalLocation"`, `"results":[]`} {
		if !bytes.Contains(data, []byte(key)) {
			t.Fatalf("merged JSON lacks %s", key)
		}
	}
	if bytes.Contains(data, []byte(`"region":{}`)) || bytes.Contains(data, []byte("null")) {
		t.Fatalf("merged JSON has empty fields: %s", data)
	}
}

func TestMergeNothing(t *testing.T) {
	out := Merge()
	data, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !bytes.Contains(data, []byte(`"runs":[]`)) {
		t.Fatalf("empty merge = %s", data)
	}
}

func TestRewriteURI(t *testing.T) {
	lg := Merge(parseFixture(t, "whac-secret.sarif"), parseFixture(t, "lexiscope-style.sarif"))
	if n := lg.RewriteURI("content.md", "jira:draft/comment"); n != 4 {
		t.Fatalf("rewrote %d URIs, want 4", n)
	}
	if n := lg.RewriteURI("content.md", "x"); n != 0 {
		t.Fatalf("second rewrite changed %d URIs", n)
	}
	data, err := json.Marshal(lg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if bytes.Contains(data, []byte(`"uri":"content.md"`)) {
		t.Fatal("old URI must not remain")
	}
	if got := bytes.Count(data, []byte(`"uri":"jira:draft/comment"`)); got != 4 {
		t.Fatalf("new URI count = %d", got)
	}
}

func TestCountDefaultLevel(t *testing.T) {
	lg := Log{Version: Version, Runs: []Run{{Results: []Result{
		{Level: ""}, {Level: LevelNote}, {Level: LevelNone}, {Level: "odd"}, {Level: LevelError},
	}}}}
	c := lg.Count()
	want := Counts{Error: 1, Warning: 2, Note: 1, None: 1}
	if c != want {
		t.Fatalf("counts = %+v, want %+v", c, want)
	}
}

func TestErrorText(t *testing.T) {
	if ErrTooLarge.Error() != string(ErrTooLarge) {
		t.Fatal("error text must match the constant")
	}
}

func FuzzParse(f *testing.F) {
	f.Add(loadFixture(f, "whac-secret.sarif"))
	f.Add(loadFixture(f, "lexiscope-style.sarif"))
	f.Add([]byte(`{"version":"2.1.0","runs":[{"results":[{"locations":[{}]}]}]}`))
	f.Add([]byte(`{"version":"2.1.0","runs":null}`))
	f.Add([]byte("{"))
	f.Fuzz(func(t *testing.T, data []byte) {
		lg, err := Parse(bytes.NewReader(data), 1<<16)
		if err != nil {
			return
		}
		out := Merge(lg, lg)
		out.RewriteURI("content.md", "jira:draft/issue")
		if out.Count().Total() != 2*lg.Count().Total() {
			t.Fatal("merge must keep every result")
		}
		if _, err := json.Marshal(out); err != nil {
			t.Fatalf("marshal merged log: %v", err)
		}
	})
}
