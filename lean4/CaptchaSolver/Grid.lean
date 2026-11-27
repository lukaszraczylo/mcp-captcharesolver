import Mathlib

/-!
# Grid tile output

Models the tile list that `solve_grid_captcha` returns and the caller clicks.

Go source: `internal/captcha/grid.go` `SolveGrid`, `normalizeTiles`, `mapCentroids`.

Omitted: the vision model itself (its tiles are an arbitrary `List ℤ`), JSON
decoding, and pixel geometry (`cent` is an arbitrary function).
-/

namespace CaptchaSolver.Grid

/-- Tile bound: `some n` for an `n`-cell grid, `none` when rows or cols are unknown. -/
def inRange (n : Option ℕ) (t : ℤ) : Bool :=
  match n with
  | some n => decide (0 ≤ t) && decide (t < n)
  | none => decide (0 ≤ t)

/-- `internal/captcha/grid.go` `normalizeTiles`: drop out-of-range tiles, dedupe, sort. -/
def normalize (n : Option ℕ) (l : List ℤ) : List ℤ :=
  (l.filter (inRange n)).toFinset.sort (· ≤ ·)

/-- A grid cell toggles on every click, so a cell ends selected iff it was clicked an
odd number of times. -/
def selected (clicks : List ℤ) (t : ℤ) : Prop := clicks.count t % 2 = 1

instance (clicks : List ℤ) (t : ℤ) : Decidable (selected clicks t) := by
  unfold selected; infer_instance

theorem selected_iff_mem_of_nodup {l : List ℤ} (h : l.Nodup) (t : ℤ) :
    selected l t ↔ t ∈ l := by
  unfold selected
  by_cases ht : t ∈ l
  · simp [List.count_eq_one_of_mem h ht, ht]
  · simp [List.count_eq_zero_of_not_mem ht, ht]

theorem mem_normalize {n : Option ℕ} {l : List ℤ} {t : ℤ} :
    t ∈ normalize n l ↔ t ∈ l ∧ inRange n t = true := by
  simp [normalize, Finset.mem_sort, List.mem_toFinset]

theorem normalize_nodup (n : Option ℕ) (l : List ℤ) : (normalize n l).Nodup :=
  Finset.sort_nodup _ _

theorem normalize_sortedLT (n : Option ℕ) (l : List ℤ) : (normalize n l).SortedLT :=
  Finset.sortedLT_sort _

/-- Clicking the normalized list selects exactly the in-range tiles the model reported. -/
theorem selected_normalize (n : Option ℕ) (l : List ℤ) (t : ℤ) :
    selected (normalize n l) t ↔ t ∈ l ∧ inRange n t = true := by
  rw [selected_iff_mem_of_nodup (normalize_nodup n l), mem_normalize]

/-- Flaw in the unnormalized single-sample path: a repeated tile is clicked twice and
ends deselected, although the model reported it. -/
theorem raw_duplicate_deselects : (4 : ℤ) ∈ [4, 4] ∧ ¬ selected [4, 4] 4 := by decide

/-- `internal/captcha/grid.go` `mapCentroids`: skips tiles outside the grid. -/
def mapCentroids {α : Type*} (n : ℕ) (cent : ℤ → α) (l : List ℤ) : List α :=
  l.filterMap fun t => if inRange (some n) t then some (cent t) else none

theorem mapCentroids_eq_map {α : Type*} (n : ℕ) (cent : ℤ → α) :
    ∀ l : List ℤ, (∀ t ∈ l, inRange (some n) t = true) →
      mapCentroids n cent l = l.map cent
  | [], _ => rfl
  | t :: ts, h => by
    have ht := h t (by simp)
    have hts := mapCentroids_eq_map n cent ts (fun x hx => h x (by simp [hx]))
    simp only [mapCentroids] at hts ⊢
    simp [ht, hts]

/-- After normalization `Centroids[i]` is the centre of `Tiles[i]` for every `i`. -/
theorem mapCentroids_normalize {α : Type*} (n : ℕ) (cent : ℤ → α) (l : List ℤ) :
    mapCentroids n cent (normalize (some n) l) = (normalize (some n) l).map cent :=
  mapCentroids_eq_map n cent _ fun _ ht => (mem_normalize.mp ht).2

/-- Flaw in the unnormalized path: with tiles `[9, 2]` on a 3x3 grid the centroid list
has one entry, so `Centroids[0]` (the centre of tile 2) pairs with tile 9. -/
theorem raw_centroids_misaligned :
    (mapCentroids 9 id [9, 2]).length ≠ [(9 : ℤ), 2].length := by decide

end CaptchaSolver.Grid
