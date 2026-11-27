import Mathlib

/-!
# Self-consistency voting

Go source: `internal/captcha/text.go` `SolveText`, `voteText`;
`internal/captcha/grid.go` `SolveGrid`; `internal/captcha/vote.go` `clampSamples`.

Omitted: the model answers (arbitrary lists), confidence tie-breaks, and Unicode case
folding (`key` is an arbitrary function; Go uses `strings.ToLower`).
-/

namespace CaptchaSolver.Vote

/-- `internal/captcha/vote.go` `maxSamples`. -/
def maxSamples : ℕ := 15

/-- `internal/captcha/vote.go` `clampSamples`. -/
def clampSamples (s : ℕ) : ℕ := min s maxSamples

/-- Each sample is one solve with at most one stricter retry
(`internal/captcha/text.go` `solveTextOnce`, `internal/captcha/grid.go` `solveGridOnce`). -/
def maxCalls (samples : ℕ) : ℕ := 2 * clampSamples samples

/-- One tool call makes at most 30 LLM requests and reserves at most 15 result slots,
whatever `samples` the caller sends. Before the clamp the request count was `2 * samples`
and `make(..., 0, samples)` reserved `samples` slots, so `samples = 2^40` panicked. -/
theorem maxCalls_le (s : ℕ) : maxCalls s ≤ 30 ∧ clampSamples s ≤ maxSamples := by
  simp only [maxCalls, clampSamples, maxSamples]; omega

/-- The clamp keeps every in-range request unchanged. -/
theorem clampSamples_of_le {s : ℕ} (h : s ≤ maxSamples) : clampSamples s = s :=
  min_eq_left h

/-- Votes for the case-folded class of `a` (Go: `counts[strings.ToLower(text)]`). -/
def classVotes {α β : Type*} [DecidableEq β] (key : α → β) (l : List α) (a : α) : ℕ :=
  l.countP fun x => key x = key a

/-- Folding never loses votes: the class of `a` has at least as many votes as `a` alone. -/
theorem count_le_classVotes {α β : Type*} [DecidableEq α] [DecidableEq β]
    (key : α → β) (l : List α) (a : α) : l.count a ≤ classVotes key l a := by
  unfold classVotes
  rw [List.count_eq_countP]
  apply List.countP_mono_left
  intro x _ hx
  have : x = a := by simpa using hx
  simp [this]

/-- Flaw in case-sensitive counting of a case-insensitive captcha: with answers
`Ab`, `ab`, `XY` (modelled as `10`, `11`, `20` with `key = (· / 10)`) every raw text has one
vote, so the tie-break may pick `XY`, while the folded class of `ab` holds two of three. -/
theorem raw_votes_split :
    let l : List ℕ := [10, 11, 20]
    let key : ℕ → ℕ := (· / 10)
    l.count 10 = 1 ∧ l.count 11 = 1 ∧ l.count 20 = 1 ∧
      classVotes key l 11 = 2 ∧ 2 * classVotes key l 11 > l.length := by
  decide

end CaptchaSolver.Vote
