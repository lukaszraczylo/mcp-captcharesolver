package captcha

import (
	"context"
	"reflect"
	"testing"

	"github.com/lukaszraczylo/captcha-solver-mcp/internal/imageutil"
	"github.com/lukaszraczylo/captcha-solver-mcp/internal/llm"
)

// Conformance tests for lean4/CaptchaSolver/{Grid,Vote,Json}.lean.

func TestMaxSamplesPinned(t *testing.T) {
	if maxSamples != 15 { // lean4/CaptchaSolver/Vote.lean maxSamples
		t.Fatalf("maxSamples = %d, Lean model says 15", maxSamples)
	}
}

func TestSolveGridNormalizesTiles(t *testing.T) {
	tests := []struct {
		name      string
		resp      string
		rows      int
		cols      int
		wantTiles []int
		wantCents []imageutil.Point
	}{
		{
			name: "good: already clean",
			resp: `{"tiles":[0,4]}`,
			rows: 3, cols: 3,
			wantTiles: []int{0, 4},
			wantCents: []imageutil.Point{{X: 50, Y: 50}, {X: 150, Y: 150}},
		},
		{
			name: "bad: duplicate, out of range and negative tiles",
			resp: `{"tiles":[9,2,2,-1,4]}`,
			rows: 3, cols: 3,
			wantTiles: []int{2, 4},
			wantCents: []imageutil.Point{{X: 250, Y: 50}, {X: 150, Y: 150}},
		},
		{
			name: "edge: every tile out of range",
			resp: `{"tiles":[9,10]}`,
			rows: 3, cols: 3,
			wantTiles: []int{},
			wantCents: []imageutil.Point{},
		},
		{
			name: "edge: unknown grid keeps non-negative tiles, no centroids",
			resp: `{"tiles":[7,3,7,-2]}`,
			rows: 0, cols: 0,
			wantTiles: []int{3, 7},
			wantCents: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &llm.Fake{VisionResp: tt.resp}
			res, err := SolveGrid(context.Background(), f, []byte{1}, "image/png", GridOptions{
				Rows: tt.rows, Cols: tt.cols, ImageWidth: 300, ImageHeight: 300,
			})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(res.Tiles, tt.wantTiles) {
				t.Fatalf("tiles = %v, want %v", res.Tiles, tt.wantTiles)
			}
			if !reflect.DeepEqual(res.Centroids, tt.wantCents) {
				t.Fatalf("centroids = %v, want %v", res.Centroids, tt.wantCents)
			}
		})
	}
}

func TestSolveGridVotingDropsOutOfRange(t *testing.T) {
	f := &llm.Fake{VisionResponses: []string{
		`{"tiles":[1,12]}`, `{"tiles":[1,12]}`, `{"tiles":[1]}`,
	}}
	res, err := SolveGrid(context.Background(), f, []byte{1}, "image/png", GridOptions{
		Rows: 3, Cols: 3, Samples: 3, ImageWidth: 300, ImageHeight: 300,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Tiles, []int{1}) || len(res.Centroids) != 1 {
		t.Fatalf("tiles = %v centroids = %v, want [1] with one centroid", res.Tiles, res.Centroids)
	}
}

func TestSamplesClamped(t *testing.T) {
	tests := []struct {
		name    string
		samples int
		want    int
	}{
		{"good: in range", 3, 3},
		{"edge: at cap", maxSamples, maxSamples},
		{"bad: above cap", maxSamples + 1, maxSamples},
		{"bad: huge", 1 << 40, maxSamples},
	}
	for _, tt := range tests {
		t.Run("grid "+tt.name, func(t *testing.T) {
			f := &llm.Fake{VisionResp: `{"tiles":[0]}`}
			if _, err := SolveGrid(context.Background(), f, []byte{1}, "image/png", GridOptions{
				Rows: 3, Cols: 3, Samples: tt.samples,
			}); err != nil {
				t.Fatal(err)
			}
			if len(f.VisionCalls) != tt.want {
				t.Fatalf("vision calls = %d, want %d", len(f.VisionCalls), tt.want)
			}
		})
		t.Run("text "+tt.name, func(t *testing.T) {
			f := &llm.Fake{VisionResp: `{"text":"ab"}`}
			if _, err := SolveText(context.Background(), f, []byte{1}, "image/png", TextOptions{
				Samples: tt.samples,
			}); err != nil {
				t.Fatal(err)
			}
			if len(f.VisionCalls) != tt.want {
				t.Fatalf("vision calls = %d, want %d", len(f.VisionCalls), tt.want)
			}
		})
	}
}

func TestSolveTextVotingCaseFolding(t *testing.T) {
	responses := []string{
		`{"text":"AbC","confidence":0.5}`,
		`{"text":"abc","confidence":0.5}`,
		`{"text":"XYZ","confidence":0.99}`,
	}
	tests := []struct {
		name          string
		wantText      string
		wantConf      float64
		caseSensitive bool
	}{
		{name: "good: case-insensitive folds AbC and abc", wantText: "abc", wantConf: 2.0 / 3.0},
		{name: "edge: case-sensitive keeps them apart", caseSensitive: true, wantText: "XYZ", wantConf: 1.0 / 3.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &llm.Fake{VisionResponses: responses}
			res, err := SolveText(context.Background(), f, []byte{1}, "image/png", TextOptions{
				Samples: 3, CaseSensitive: tt.caseSensitive,
			})
			if err != nil {
				t.Fatal(err)
			}
			if res.Text != tt.wantText || res.Confidence != tt.wantConf {
				t.Fatalf("got %q (%.3f), want %q (%.3f)", res.Text, res.Confidence, tt.wantText, tt.wantConf)
			}
		})
	}
}

func TestExtractJSONStringLiterals(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"good: close brace inside string", `{"text":"a}b","confidence":0.9}`, `{"text":"a}b","confidence":0.9}`},
		{"good: open brace inside string", `x {"text":"{{"} y`, `{"text":"{{"}`},
		{"edge: escaped quote then brace", `{"text":"\"}"} tail`, `{"text":"\"}"}`},
		{"edge: escaped backslash ends string", `{"text":"\\"} tail`, `{"text":"\\"}`},
		{"edge: lean braceInString", `{"t":"}"}`, `{"t":"}"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractJSON(tt.in); got != tt.want {
				t.Fatalf("extractJSON(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSolveTextBraceCharacter(t *testing.T) {
	f := &llm.Fake{VisionResp: `{"text":"7}k2","confidence":0.8}`}
	res, err := SolveText(context.Background(), f, []byte{1}, "image/png", TextOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "7}k2" {
		t.Fatalf("text = %q, want 7}k2", res.Text)
	}
}
