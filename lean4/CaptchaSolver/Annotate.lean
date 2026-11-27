import Mathlib

/-!
# Grid overlay lines

Go source: `internal/imageutil/preprocess.go` `AnnotateGrid`, horizontal-line loop.

A horizontal cell boundary at row `y` is drawn 2 pixels thick: rows `y` and `y + 1`, for
every column `x` in `[minX, maxX)`. Omitted: colours, labels and the vertical lines.
-/

namespace CaptchaSolver.Annotate

/-- Pixels of the second row (`y + 1`) that the previous loop set: `(x + 1, y + 1)`. -/
def secondRowOld (minX maxX : ℕ) : Finset ℕ := (Finset.Ico minX maxX).image (· + 1)

/-- `internal/imageutil/preprocess.go` `AnnotateGrid`: sets `(x, y + 1)`. -/
def secondRowNew (minX maxX : ℕ) : Finset ℕ := Finset.Ico minX maxX

/-- The new loop draws the second row under every pixel of the first row. -/
theorem secondRowNew_covers (minX maxX x : ℕ) (hx : x ∈ Finset.Ico minX maxX) :
    x ∈ secondRowNew minX maxX := hx

/-- Flaw in the previous loop: the second row starts one pixel right of the first, so the
left-edge pixel `(minX, y + 1)` is never drawn and the line is a skewed stair. -/
theorem secondRowOld_misses_left (minX maxX : ℕ) : minX ∉ secondRowOld minX maxX := by
  simp [secondRowOld]

end CaptchaSolver.Annotate
