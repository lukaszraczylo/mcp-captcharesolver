# Lean models

These Lean 4 models state the invariants that the Go code must keep. Each module cites the Go functions it models. Every theorem is proved about the model, not about the Go code. The Go conformance tests pin the constants and behaviour that the proofs depend on.

| Module | Go code | Main theorems |
|---|---|---|
| `Grid.lean` | `internal/captcha/grid.go` | `selected_normalize`, `mapCentroids_normalize` |
| `Vote.lean` | `internal/captcha/vote.go`, `text.go` | `maxCalls_le`, `count_le_classVotes` |
| `Json.lean` | `internal/captcha/json.go` | `endNew_eq_endOld`, `endNew_whole` |
| `Image.lean` | `internal/imageutil/preprocess.go` | `accepts_iff`, `alloc_le`, `product_guard_wraps` |
| `Annotate.lean` | `internal/imageutil/preprocess.go` | `secondRowNew_covers` |
| `Audio.lean` | `internal/llm/gemini.go` | `audioMIME_roundtrip` |

## Checks

Run these commands from `lean4/`:

```sh
lake build                                # no sorry, no admit
lake env lean scripts/axioms.lean         # only propext, Classical.choice, Quot.sound
python3 scripts/check_citations.py        # every cited Go file and symbol exists
go test -race -run 'Pinned|Normalizes|Clamped|CaseFolding|StringLiterals|Bomb|CheckPixels|LeftEdge|MIME' ../internal/...
```

When you change a cited Go function, update its model and theorems in the same commit.
