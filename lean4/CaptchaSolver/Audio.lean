import Mathlib

/-!
# Gemini audio media type

Go source: `internal/llm/gemini.go` `audioMIME`, `Transcribe`;
`internal/mcp/tools.go` `solveAudio` picks the file name from the sniffed media type.

Omitted: magic-byte sniffing (`internal/imageutil/imageutil.go` `sniff`); the file name is
the input.
-/

namespace CaptchaSolver.Audio

/-- `internal/mcp/tools.go` `solveAudio`: `audio/mpeg` gives `audio.mp3`, else `audio.wav`. -/
def fileName (sniffed : String) : String :=
  if sniffed = "audio/mpeg" then "audio.mp3" else "audio.wav"

/-- `internal/llm/gemini.go` `audioMIME`. -/
def audioMIME (name : String) : String :=
  if name.endsWith ".mp3" then "audio/mpeg" else "audio/wav"

/-- The previous `Transcribe` sent this constant for every file. -/
def oldMIME (_ : String) : String := "audio/wav"

/-- Round trip: the media type sent to Gemini equals the sniffed type for both formats. -/
theorem audioMIME_roundtrip :
    audioMIME (fileName "audio/mpeg") = "audio/mpeg" ∧
      audioMIME (fileName "audio/wav") = "audio/wav" := by
  decide +kernel

/-- Flaw in the previous code: an MP3 captcha was labelled `audio/wav`. -/
theorem oldMIME_mislabels_mp3 : oldMIME (fileName "audio/mpeg") ≠ "audio/mpeg" := by decide +kernel

end CaptchaSolver.Audio
