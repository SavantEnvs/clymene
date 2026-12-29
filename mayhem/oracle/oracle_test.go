// Known-answer tests for the code the fuzz targets reach. mayhem/test.sh runs the compiled binary
// and compares its pass count, so a neutered program (or one that always returns the same thing) fails.
package oracle

import (
	"testing"

	"github.com/Clymene-project/Clymene/cmd/promtail/app/logentry/logql"
	"github.com/Clymene-project/Clymene/model/labels"
	"github.com/Clymene-project/Clymene/model/relabel"
	"github.com/Clymene-project/Clymene/model/rulefmt"
	"github.com/Clymene-project/Clymene/model/textparse"
	"github.com/Clymene-project/Clymene/plugin/storage/kafka"
	"gopkg.in/yaml.v2"
)

func TestParseMatchers(t *testing.T) {
	ms, err := logql.ParseMatchers(`{job="api", env!="dev"}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 || ms[0].Name != "job" || ms[0].Value != "api" || ms[0].Type != labels.MatchEqual ||
		ms[1].Name != "env" || ms[1].Value != "dev" || ms[1].Type != labels.MatchNotEqual {
		t.Fatalf("unexpected matchers: %v", ms)
	}
}

func TestParseMatchersInvalid(t *testing.T) {
	if _, err := logql.ParseMatchers(`{job=`); err == nil {
		t.Fatal("expected a parse error")
	}
}

func TestParseExprFilter(t *testing.T) {
	e, err := logql.ParseExpr(`{app="foo"} |= "error"`)
	if err != nil {
		t.Fatal(err)
	}
	if e == nil {
		t.Fatal("nil expr")
	}
	if _, err := logql.ParseExpr(`{app="foo"} |= `); err == nil {
		t.Fatal("expected a parse error")
	}
}

func TestTextParse(t *testing.T) {
	in := "# HELP http_requests_total Total requests.\n# TYPE http_requests_total counter\nhttp_requests_total{code=\"200\",method=\"get\"} 1027 1395066363000\n"
	p := textparse.New([]byte(in), "text/plain; version=0.0.4")
	var series, helps, types int
	for {
		e, err := p.Next()
		if err != nil {
			break
		}
		switch e {
		case textparse.EntryHelp:
			n, h := p.Help()
			if string(n) != "http_requests_total" || string(h) != "Total requests." {
				t.Fatalf("help: %q %q", n, h)
			}
			helps++
		case textparse.EntryType:
			n, ty := p.Type()
			if string(n) != "http_requests_total" || ty != textparse.MetricTypeCounter {
				t.Fatalf("type: %q %q", n, ty)
			}
			types++
		case textparse.EntrySeries:
			_, ts, v := p.Series()
			var l labels.Labels
			p.Metric(&l)
			if v != 1027 || ts == nil || *ts != 1395066363000 || l.Get("code") != "200" ||
				l.Get("method") != "get" || l.Get("__name__") != "http_requests_total" {
				t.Fatalf("series: %v %v %v", l, ts, v)
			}
			series++
		}
	}
	if series != 1 || helps != 1 || types != 1 {
		t.Fatalf("entries: %d %d %d", series, helps, types)
	}
}

func TestOpenMetrics(t *testing.T) {
	in := "# TYPE foo counter\nfoo_total 17\n# EOF\n"
	p := textparse.New([]byte(in), "application/openmetrics-text")
	n := 0
	for {
		e, err := p.Next()
		if err != nil {
			break
		}
		if e == textparse.EntrySeries {
			_, _, v := p.Series()
			if v != 17 {
				t.Fatalf("value %v", v)
			}
			n++
		}
	}
	if n != 1 {
		t.Fatalf("series: %d", n)
	}
}

func TestRelabelReplace(t *testing.T) {
	var c relabel.Config
	y := "source_labels: [job]\nregex: 'n(.*)'\ntarget_label: out\nreplacement: 'x-$1'\naction: replace\n"
	if err := yaml.Unmarshal([]byte(y), &c); err != nil {
		t.Fatal(err)
	}
	got := relabel.Process(labels.FromStrings("job", "node", "a", "b"), &c)
	if got.Get("out") != "x-ode" || got.Get("job") != "node" || got.Get("a") != "b" {
		t.Fatalf("got %v", got)
	}
}

func TestRelabelDrop(t *testing.T) {
	var c relabel.Config
	if err := yaml.Unmarshal([]byte("source_labels: [job]\nregex: node\naction: drop\n"), &c); err != nil {
		t.Fatal(err)
	}
	if got := relabel.Process(labels.FromStrings("job", "node"), &c); got != nil {
		t.Fatalf("expected drop, got %v", got)
	}
	if got := relabel.Process(labels.FromStrings("job", "other"), &c); got.Get("job") != "other" {
		t.Fatalf("expected keep, got %v", got)
	}
}

func TestRelabelInvalid(t *testing.T) {
	var c relabel.Config
	if err := yaml.Unmarshal([]byte("action: hashmod\n"), &c); err == nil {
		t.Fatal("hashmod without modulus must be rejected")
	}
}

func TestRuleFmt(t *testing.T) {
	good := "groups:\n- name: g\n  rules:\n  - record: job:up:sum\n    expr: sum(up) by (job)\n"
	rg, errs := rulefmt.Parse([]byte(good))
	if len(errs) != 0 || len(rg.Groups) != 1 || rg.Groups[0].Name != "g" || len(rg.Groups[0].Rules) != 1 {
		t.Fatalf("good rules: %v %v", rg, errs)
	}
	bad := "groups:\n- name: g\n  rules:\n  - record: x\n    expr: sum(\n"
	if _, errs := rulefmt.Parse([]byte(bad)); len(errs) == 0 {
		t.Fatal("expected validation error for bad expr")
	}
}

func TestKafkaJSON(t *testing.T) {
	ts, err := kafka.NewJSONUnmarshaller().Unmarshal([]byte(`{"timeseries":[{"labels":[{"name":"a","value":"b"}],"samples":[{"value":2.5,"timestamp":7}]}]}`))
	if err != nil || len(ts) != 1 || len(ts[0].Labels) != 1 || ts[0].Labels[0].Name != "a" ||
		ts[0].Labels[0].Value != "b" || ts[0].Samples[0].Value != 2.5 || ts[0].Samples[0].Timestamp != 7 {
		t.Fatalf("got %v %v", ts, err)
	}
	if _, err := kafka.NewJSONUnmarshaller().Unmarshal([]byte(`{`)); err == nil {
		t.Fatal("expected error")
	}
}
