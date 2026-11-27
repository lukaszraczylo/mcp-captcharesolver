import Mathlib

/-!
# Decoded image memory bound

Go source: `internal/imageutil/preprocess.go` `checkPixels`, `Upscale`, `AnnotateGrid`.

`image.Decode` allocates the full RGBA canvas from the header dimensions before it reads
pixel data, so a header of a few bytes can ask for gigabytes. The guard reads the header
with `image.DecodeConfig` first.

Omitted: decoder internals; RGBA is modelled at 4 bytes per pixel. Go `int` is 64-bit.
PNG and JPEG widths and heights are below `2^31`.
-/

namespace CaptchaSolver.Image

/-- `internal/imageutil/preprocess.go` `maxPixels` (2^26 pixels, 256 MiB as RGBA). -/
def maxPixels : ℕ := 67108864

/-- `internal/imageutil/preprocess.go` `checkPixels` accepts the header iff this holds. -/
def accepts (w h f : ℕ) : Prop := w * h ≤ maxPixels / (f * f)

/-- The guard is exact: it accepts iff the scaled canvas fits the pixel budget. -/
theorem accepts_iff {w h f : ℕ} (hf : 0 < f) : accepts w h f ↔ w * h * (f * f) ≤ maxPixels :=
  Nat.le_div_iff_mul_le (Nat.mul_pos hf hf)

/-- With the guard, every canvas the code allocates (source `w*h`, upscaled `wf*hf`) fits in
256 MiB. -/
theorem alloc_le {w h f : ℕ} (hf : 0 < f) (ha : accepts w h f) :
    4 * (w * h) ≤ 4 * maxPixels ∧ 4 * ((w * f) * (h * f)) ≤ 4 * maxPixels := by
  have h1 := (accepts_iff hf).mp ha
  have hf1 : 1 ≤ f * f := Nat.one_le_iff_ne_zero.mpr (Nat.mul_pos hf hf).ne'
  refine ⟨?_, ?_⟩
  · have : w * h ≤ w * h * (f * f) := Nat.le_mul_of_pos_right _ (by omega)
    omega
  · have : (w * f) * (h * f) = w * h * (f * f) := by ring
    omega

/-- The guard's product `w * h` cannot overflow a 64-bit signed `int`. -/
theorem guard_no_overflow {w h : ℕ} (hw : w < 2 ^ 31) (hh : h < 2 ^ 31) : w * h < 2 ^ 63 := by
  calc w * h < 2 ^ 31 * 2 ^ 31 := Nat.mul_lt_mul'' hw hh
    _ ≤ 2 ^ 63 := by norm_num

/-- Why the guard divides instead of multiplying: the product form `w*h*f*f > maxPixels`
wraps in 64-bit `int`. A 2147437481 x 238614424 header at `f = 6` wraps to 64182368 and
passes, although the true canvas is 2^64 + 64182368 pixels. -/
theorem product_guard_wraps :
    let w := 2147437481
    let h := 238614424
    w < 2 ^ 31 ∧ h < 2 ^ 31 ∧ (w * h * 36) % 2 ^ 64 ≤ maxPixels ∧ ¬ accepts w h 6 := by
  simp only [accepts, maxPixels]; norm_num

end CaptchaSolver.Image
