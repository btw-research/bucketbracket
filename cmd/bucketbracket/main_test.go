package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	bb "github.com/btw-research/bucketbracket"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, e := os.ReadFile("../../examples/" + name)
	if e != nil {
		t.Fatal(e)
	}
	return strings.TrimSpace(string(data))
}

func cli(t *testing.T, src string, args ...string) result {
	t.Helper()
	var buf, usage bytes.Buffer
	if e := start(args, strings.NewReader(src), &buf, &usage); e != nil {
		t.Fatal(e)
	}
	var r result
	if e := json.Unmarshal(buf.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	return r
}

func reject(t *testing.T, src string, args ...string) {
	t.Helper()
	var buf, usage bytes.Buffer
	if e := start(args, strings.NewReader(src), &buf, &usage); e == nil || buf.Len() != 0 {
		t.Fatalf("accepted or partial output %v %q", args, src)
	}
}

func TestTwoRequests(t *testing.T) {
	row := fixture(t, "ambiguous.jsonl")
	r := cli(t, row, "-at", "1", "-goal", "1")
	if r.Verdict != bb.Unknown || *r.Range != (bb.Range{Min: 0, Max: 2, Count: 2}) {
		t.Fatal(r)
	}
	r = cli(t, row, "-at", "1", "-goal", "1", "-sum", "binary64")
	if r.Verdict != bb.Unknown || *r.Range != (bb.Range{Min: 1, Max: 2, Count: 2}) {
		t.Fatal(r)
	}
	w := cli(t, fixture(t, "window.json"), "-at", "1", "-goal", "1", "-sum", "binary64", "-matrix", "duration_seconds")
	if w.Verdict != bb.Fail || w.History.Net != *r.Range || *w.Range != (bb.Range{Min: 1, Max: 1, Count: 2}) {
		t.Fatal(w)
	}
	reject(t, `{"bounds":["1","+Inf"],"cumulative":[0,1],"count":1,"sum_text":"0.5"}`, "-at", "1", "-sum", "binary64")
}

func TestHiddenCounter(t *testing.T) {
	const actual = 8429 // Recorded at 5 ms before removing this boundary.
	sample := fixture(t, "hidden.jsonl")
	var input row
	if err := json.Unmarshal([]byte(sample), &input); err != nil {
		t.Fatal(err)
	}
	// Remove all finite boundaries for the control with count and total alone.
	input.Bounds = []string{"+Inf"}
	input.Cumulative = []*uint64{input.Count}
	control, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	counts := cli(t, sample, "-at", ".005", "-goal", ".9")
	sum := cli(t, string(control), "-at", ".005", "-goal", ".9", "-sum", "binary64")
	both := cli(t, sample, "-at", ".005", "-goal", ".9", "-sum", "binary64")
	if *counts.Range != (bb.Range{Min: 0, Max: 8438, Count: 8448}) || counts.Verdict != bb.Unknown {
		t.Fatal(counts)
	}
	if *sum.Range != (bb.Range{Min: 7570, Max: 8448, Count: 8448}) || sum.Verdict != bb.Unknown {
		t.Fatal(sum)
	}
	if *both.Range != (bb.Range{Min: 7621, Max: 8438, Count: 8448}) || both.Verdict != bb.Pass {
		t.Fatal(both)
	}
	for _, r := range []result{counts, sum, both} {
		if r.Range.Min > actual || r.Range.Max < actual {
			t.Fatalf("withheld count %d outside %v", actual, *r.Range)
		}
	}
}

func TestRows(t *testing.T) {
	sample := fixture(t, "hidden.jsonl")
	r := cli(t, sample, "-at", ".005", "-goal", "0.9", "-sum", "binary64", "-examples")
	if r.Verdict != bb.Pass || r.ID != "grafana-5ms" || r.Goal != "9/10" || r.Range.Min != 7621 || r.Range.Max != 8438 || len(r.Examples) != 2 {
		t.Fatal(r)
	}
	r = cli(t, sample, "-at", "5e-3")
	if r.Verdict != bb.Unknown || r.Range.Min != 0 || r.Model != "ignore" {
		t.Fatal(r)
	}
	r = cli(t, sample, "-at", "1e-2", "-examples")
	if r.Range.Min != 8438 || r.Range.Max != 8438 || len(r.Examples) != 1 {
		t.Fatal(r)
	}
	for _, v := range []string{"", "-1", "1.1", "1/0", "03/4", "NaN", "1e-9999999999", "2/1", "0x10", "0/0"} {
		reject(t, sample, "-at", "1", "-goal", v)
	}
	for _, v := range []string{"", "1/2", "NaN", "-1", "1e-999", "1e999", "1_0", "0x10", "+Inf"} {
		reject(t, sample, "-at", v)
	}
	for _, bad := range []string{
		"", `{"count":0}`, "{", "null",
		strings.Replace(sample, `"sum_text"`, `"other"`, 1),
		strings.Replace(sample, "8438", "null", 1),
		strings.Replace(sample, "8438", "1.1", 1),
		strings.Replace(sample, "0.025", "0.01", 1),
		strings.Replace(sample, "0.025", "0.00000001", 1),
		strings.Replace(sample, "0.025", "NaN", 1),
		strings.Replace(sample, "4.392037351999989", "NaN", 1),
		strings.Replace(sample, "+Inf", "Inf", 1),
		strings.Replace(sample, "8448]", "8447]", 1),
	} {
		reject(t, bad, "-at", "1", "-sum", "binary64")
	}
	reject(t, sample+"\n{}", "-at", "1")
	reject(t, sample, "-at", "1", "-sum", "approx")
	reject(t, sample, "-at", "1", "path")
	reject(t, sample, "-matrix", "x", "-at", "1", "-examples")
}

const matrix = `{"status":"success","data":{"resultType":"matrix","result":[
{"metric":{"__name__":"d_count","group":"a"},"values":[[1,"0"],[2.001,"1"],[3,"2"]]},
{"metric":{"__name__":"d_sum","group":"a"},"values":[[1,"0"],[2.001,"0.1"],[3,"1.2"]]},
{"metric":{"__name__":"d_bucket","group":"a","le":"+Inf"},"values":[[1,"0"],[2.001,"1"],[3,"2"]]},
{"metric":{"__name__":"d_bucket","group":"a","le":"10"},"values":[[1,"0"],[2.001,"1"],[3,"2"]]}
]}}`

func TestWindow(t *testing.T) {
	args := []string{"-at", "1", "-sum", "binary64", "-matrix", "d", "-goal", "1"}
	r := cli(t, matrix, args...)
	if r.Labels["group"] != "a" || r.Verdict != bb.Fail || r.Start.String() != "1" || r.End.String() != "3" || r.History.Intervals != 2 || *r.Range != (bb.Range{Min: 1, Max: 1, Count: 2}) {
		t.Fatal(r)
	}
	for _, p := range [][2]string{
		{"success", "error"}, {"matrix", "vector"}, {"d_count", "d_sum"}, {"d_count", "d_value"},
		{"d_sum", "wrong_sum"}, {`"a"`, `"b"`}, {"+Inf", "10"}, {"+Inf", "-Inf"},
		{"2.001", "2"}, {"2.001", "1"}, {"2.001", "null"}, {`[3,"2"]`, `[3,"1"]`}, {`,[3,"2"]`, ""},
		{`[3,"2"]`, `[3,"2.00000000000000001"]`}, {`[3,"2"]`, `[3,"1.5"]`},
		{`[3,"2"]`, `[3,"9007199254740992"]`}, {`[3,"2"]`, `[3,"2","x"]`},
		{`"resultType"`, `"other"`}, {`"status"`, `"warnings":["truncated"],"status"`}, {`"1.2"`, `"NaN"`},
	} {
		t.Run(fmt.Sprint(p), func(t *testing.T) { reject(t, strings.Replace(matrix, p[0], p[1], 1), args...) })
	}
}

func TestMatrixLengthPreflight(t *testing.T) {
	for _, index := range []int{1, 2, 3} { // sum, +Inf, finite bucket
		var d response
		if err := json.Unmarshal([]byte(matrix), &d); err != nil {
			t.Fatal(err)
		}
		short := &d.Data.Result[index]
		short.Values = short.Values[:2]
		// An invalid count would fail first if we entered the allocation loop.
		d.Data.Result[0].Values[0][1] = json.RawMessage(`"bad"`)
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		var buf, usage bytes.Buffer
		args := []string{"-matrix", "d", "-at", "1", "-sum", "binary64"}
		err = start(args, bytes.NewReader(raw), &buf, &usage)
		if err == nil || !strings.Contains(err.Error(), "unequal sample counts") || buf.Len() != 0 {
			t.Fatal(index, err, buf.String())
		}
		if index == 1 {
			// Counts-only mode ignores a short sum series.
			cli(t, strings.Replace(string(raw), `"bad"`, `"0"`, 1), "-matrix", "d", "-at", "1")
		}
	}
}

func TestCounter(t *testing.T) {
	for s, want := range map[string]uint64{"0": 0, "1.0": 1, "1e3": 1000, "10.0e-1": 1, "9007199254740991": (1 << 53) - 1} {
		n, e := counter(s)
		if e != nil || n != want {
			t.Fatal(s, n, e)
		}
	}
}

func TestQuantile(t *testing.T) {
	sample := fixture(t, "hidden.jsonl")
	r := cli(t, matrix, "-quantile", "-matrix", "d", "-sum", "binary64", "-goal", "0.99")
	if r.Rank.Count != 2 || r.Rank.Rank != 2 || *r.Rank.Lower < 1.09 || *r.Rank.Upper > 1.11 || r.Range != nil {
		t.Fatal(r)
	}
	r = cli(t, sample, "-quantile", "-goal", "0.9")
	if *r.Rank.Lower != 0 || *r.Rank.Upper != .01 {
		t.Fatal(r)
	}
	reject(t, sample, "-quantile", "-goal", "0")
	reject(t, sample, "-quantile", "-at", "0.3")
	reject(t, sample, "-quantile", "-examples")
}

func TestPooled(t *testing.T) {
	var d response
	if e := json.Unmarshal([]byte(matrix), &d); e != nil {
		t.Fatal(e)
	}
	// Only the count and sum are left. The second instance had separate scrapes.
	d.Data.Result = d.Data.Result[:2]
	var v response
	if e := json.Unmarshal([]byte(strings.ReplaceAll(matrix, "\"a\"", "\"b\"")), &v); e != nil {
		t.Fatal(e)
	}
	v.Data.Result[0].Values[0][0] = json.RawMessage("1.2")
	v.Data.Result[1].Values[0][0] = json.RawMessage("1.2")
	d.Data.Result = append(d.Data.Result, v.Data.Result[:2]...)
	b, e := json.Marshal(map[string]any{"status": "success", "data": map[string]any{"resultType": "matrix", "result": d.Data.Result}})
	if e != nil {
		t.Fatal(e)
	}
	out := cli(t, string(b), "-pool", "-matrix", "d", "-sum", "binary64", "-at", "1")
	if len(out.Sources) != 2 || out.Sources[1].Start.String() != "1.2" || *out.Range != (bb.Range{Min: 2, Max: 2, Count: 4}) {
		t.Fatal(out)
	}
	out = cli(t, string(b), "-pool", "-matrix", "d", "-sum", "binary64", "-quantile")
	if out.Rank.Count != 4 || *out.Rank.Upper > 1.101 {
		t.Fatal(out)
	}
	reject(t, fixture(t, "hidden.jsonl"), "-pool", "-at", "0")
}
