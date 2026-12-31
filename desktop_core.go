package main

const (
	appVersion    = "4.0.0-alpha.3"
	previewDir    = "KayDeckPreview4"
	themeEndfield = "endfield"
	themeRhineLab = "rhinelab" // Legacy media metadata and reserved slot only.
)

func resolvedTheme(_ string) string { return themeEndfield }
func slotEnabled(slot int) bool     { return slot >= 0 && slot < tapeActiveSlotCount }
func clamp01(v float64) float64     { return min(1, max(0, v)) }

func clamp(value, low, high int) int {
	return min(max(value, low), max(low, high))
}

func absolute(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
