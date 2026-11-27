import Mathlib

/-!
# JSON object extraction from model output

Go source: `internal/captcha/json.go` `extractJSON`.

The scan starts at the first `{`. It returns the length of the first balanced object, or
`none` when the object never closes. Omitted: the `<think>` strip, which runs first, and
byte-versus-rune indexing (all characters that matter here are ASCII).
-/

namespace CaptchaSolver.Json

/-- Scanner state: brace depth, inside a string literal, after a backslash in a string. -/
structure St where
  depth : ℕ
  inStr : Bool
  esc : Bool
  deriving DecidableEq

/-- Previous `extractJSON` step: counts every brace, including braces inside strings. -/
def stepOld (d : ℕ) (c : Char) : ℕ :=
  if c = '{' then d + 1 else if c = '}' then d - 1 else d

/-- Previous `extractJSON` scan. -/
def endOld : List Char → ℕ → ℕ → Option ℕ
  | [], _, _ => none
  | c :: cs, d, i =>
    if c = '}' ∧ stepOld d c = 0 then some (i + 1) else endOld cs (stepOld d c) (i + 1)

/-- `internal/captcha/json.go` `extractJSON` step: braces count only outside strings. -/
def stepNew (s : St) (c : Char) : St :=
  if s.inStr then
    if s.esc then { s with esc := false }
    else if c = '\\' then { s with esc := true }
    else if c = '"' then { s with inStr := false }
    else s
  else if c = '"' then { s with inStr := true }
  else if c = '{' then { s with depth := s.depth + 1 }
  else if c = '}' then { s with depth := s.depth - 1 }
  else s

/-- `internal/captcha/json.go` `extractJSON` scan. -/
def endNew : List Char → St → ℕ → Option ℕ
  | [], _, _ => none
  | c :: cs, s, i =>
    if c = '}' ∧ s.inStr = false ∧ (stepNew s c).depth = 0 then some (i + 1)
    else endNew cs (stepNew s c) (i + 1)

/-- No regression: on input with no `"` the new scan ends where the old scan ended. -/
theorem endNew_eq_endOld :
    ∀ (cs : List Char) (d i : ℕ), '"' ∉ cs → endNew cs ⟨d, false, false⟩ i = endOld cs d i
  | [], _, _, _ => rfl
  | c :: cs, d, i, h => by
    have hc : c ≠ '"' := fun e => h (e ▸ List.mem_cons_self)
    have hcs : '"' ∉ cs := fun m => h (List.mem_cons_of_mem _ m)
    have hstep : stepNew ⟨d, false, false⟩ c = ⟨stepOld d c, false, false⟩ := by
      unfold stepNew stepOld
      by_cases h1 : c = '{' <;> by_cases h2 : c = '}' <;> simp_all
    simp only [endNew, endOld, hstep, true_and]
    rw [endNew_eq_endOld cs (stepOld d c) (i + 1) hcs]

/-- Model answer for a text captcha whose characters include `}`: `{"t":"}"}`. -/
def braceInString : List Char := ['{', '"', 't', '"', ':', '"', '}', '"', '}']

/-- Flaw in the old scan: it stops at the `}` inside the string and returns the
7-character prefix `{"t":"}`, which is not valid JSON. -/
theorem endOld_truncates : endOld braceInString 0 0 = some 7 := by decide

/-- The new scan returns the whole 9-character object. -/
theorem endNew_whole : endNew braceInString ⟨0, false, false⟩ 0 = some 9 := by decide

/-- Escaped quote inside a string: `{"t":"\"}"}` is one 11-character object. -/
theorem endNew_escaped_quote :
    endNew ['{', '"', 't', '"', ':', '"', '\\', '"', '}', '"', '}'] ⟨0, false, false⟩ 0 =
      some 11 := by decide

end CaptchaSolver.Json
