package captcha

// maxSamples caps self-consistency samples per tool call (lean4/CaptchaSolver/Vote.lean).
const maxSamples = 15

// clampSamples bounds a caller-supplied sample count so one call makes at most
// 2*maxSamples LLM requests.
func clampSamples(n int) int {
	return min(n, maxSamples)
}
