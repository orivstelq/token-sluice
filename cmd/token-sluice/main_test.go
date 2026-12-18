package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/orivstelq/token-sluice"
)

func TestCommandsOnWorkload(t *testing.T) {
	const fixture = "../../examples/contention.json"
	ctx := context.Background()
	var out bytes.Buffer
	var stderr bytes.Buffer
	status, err := run(ctx, []string{"compare", "-json", fixture}, nil, &out, &stderr)
	if err != nil || status != 0 {
		t.Fatalf("compare failed with %d: %v (%s)", status, err, stderr.String())
	}
	var results []sluice.Report
	if err := json.NewDecoder(&out).Decode(&results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Policy != sluice.FIFO || results[1].Policy != sluice.Aging ||
		results[1].Summary.Rejected == 0 || results[1].Summary.Finished == 0 {
		t.Fatalf("incorrect comparison summary: %+v", results)
	}
	out.Reset()
	status, err = run(ctx, []string{"inspect", "-policy", "aging", "-request", "draft", fixture}, nil, &out, &stderr)
	if err != nil || status != 0 || !strings.Contains(out.String(), "draft  finished") {
		t.Fatalf("inspect failed with %d: %v\n%s", status, err, out.String())
	}
	out.Reset()
	status, err = run(ctx, []string{"replay", "-policy", "unknown", fixture}, nil, &out, &stderr)
	if err == nil || status != 2 {
		t.Fatalf("accepted invalid policy: %d, %v", status, err)
	}
}

func TestCompareRequest(t *testing.T) {
	const path = "../../examples/contention.json"
	var out bytes.Buffer
	runCase := func(id string, flags ...string) int {
		out.Reset()
		args := append([]string{"compare", "-request", id}, flags...)
		code, _ := run(t.Context(), append(args, path), nil, &out, &bytes.Buffer{})
		return code
	}
	if runCase("draft", "-json") != 0 {
		t.Fatal("compare failed")
	}
	var rows []struct {
		Policy  sluice.Policy
		Request sluice.RequestResult
	}
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Policy != sluice.FIFO || rows[1].Policy != sluice.Aging || rows[0].Request.ID != "draft" || rows[1].Request.ID != "draft" || *rows[0].Request.End != 14 || *rows[1].Request.End != 25 {
		t.Fatal(out.String())
	}
	if runCase("over-size") != 0 || strings.Count(out.String(), "context_exceeds_pool") != 2 || !strings.Contains(out.String(), "—") {
		t.Fatal(out.String())
	}
	if runCase("missing") != 2 || out.Len() != 0 {
		t.Fatal("unknown ID produced a report")
	}
}
