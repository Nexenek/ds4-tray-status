// Package main provides the DS4 tray icon application.
// Icons are generated programmatically using Go's image package.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"sync"
)

// Icon size in pixels.
const iconSize = 64

// Standard colors for each state.
var (
	colorIdleOutline   = color.RGBA{R: 0x22, G: 0xbb, B: 0x33, A: 0xff} // green outline
	colorIdleFill      = color.RGBA{R: 0x22, G: 0xbb, B: 0x33, A: 0x00} // transparent
	colorPrefill       = color.RGBA{R: 0x22, G: 0x88, B: 0xdd, A: 0xff} // blue
	colorThinking      = color.RGBA{R: 0x22, G: 0xbb, B: 0x33, A: 0xff} // green
	colorGenerating    = color.RGBA{R: 0x22, G: 0xbb, B: 0x33, A: 0xff} // green (no bubble)
	colorSavingKV      = color.RGBA{R: 0xdd, G: 0xcc, B: 0x22, A: 0xff} // yellow
	colorError         = color.RGBA{R: 0xdd, G: 0x22, B: 0x22, A: 0xff} // red
)

// iconCache caches generated icons to avoid redrawing on every frame.
var (
	iconCacheMu sync.Mutex
	iconCache   = make(map[string][]byte)
)

// drawCircle fills a circular region in the image centered at (cx, cy) with
// the given radius and color.  If stroke > 0, only the outline ring is drawn.
func drawCircle(img *image.RGBA, cx, cy, r int, c color.Color, stroke int) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			d2 := dx*dx + dy*dy
			r2 := r * r
			if d2 <= r2 {
				if stroke > 0 {
					// Outline: only pixels near the edge.
					rInner := r - stroke
					ri2 := rInner * rInner
					if d2 <= ri2 {
						continue
					}
				}
				ix := cx + dx
				iy := cy + dy
				if ix >= 0 && ix < iconSize && iy >= 0 && iy < iconSize {
					img.Set(ix, iy, c)
				}
			}
		}
	}
}

// drawThinkingBubble draws a small rounded rectangle above the circle to
// indicate thinking mode.
func drawThinkingBubble(img *image.RGBA, cx, cy int, c color.Color) {
	bw, bh := 14, 10
	bx := cx - bw/2
	by := cy - 28
	for dy := -bh / 2; dy <= bh/2; dy++ {
		for dx := -bw / 2; dx <= bw/2; dx++ {
			// Simple rounded rect approximation.
			x := bx + dx
			y := by + dy
			dxa := dx - bw/2 + 1
			if dxa < 0 {
				dxa = -dxa
			}
			dya := dy - bh/2 + 1
			if dya < 0 {
				dya = -dya
			}
			// Corner rounding.
			if dxa <= 2 && dya <= 2 {
				if dxa*dxa+dya*dya > 4 {
					continue
				}
			}
			if x >= 0 && x < iconSize && y >= 0 && y < iconSize {
				img.Set(x, y, c)
			}
		}
	}
	// Small triangle connector below bubble.
	for dy := 1; dy <= 3; dy++ {
		for dx := -dy; dx <= dy; dx++ {
			x := cx + dx
			y := by + bh/2 + dy
			if x >= 0 && x < iconSize && y >= 0 && y < iconSize {
				img.Set(x, y, c)
			}
		}
	}
}

// pulseFactor computes a pulsing scale factor based on time and frequency.
// Returns a value in [0.0, 1.0] that oscillates.
func pulseFactor(t float64, freq float64) float64 {
	// Sine wave, scaled so that min is ~0.3 (always visible) and max is 1.0.
	v := math.Sin(t*freq) * 0.35
	return 0.65 + v
}

// generateIcon creates a single PNG-encoded icon for the given state and
// pulse value (0.0 = no pulse, 1.0 = full pulse).  If pulse is negative,
// a static outline is drawn (idle state).
func generateIcon(state string, pulse float64, thinking bool) []byte {
	iconCacheMu.Lock()
	cacheKey := fmt.Sprintf("%s/%.2f/%v", state, pulse, thinking)
	if cached, ok := iconCache[cacheKey]; ok {
		iconCacheMu.Unlock()
		return cached
	}
	iconCacheMu.Unlock()

	img := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))
	// Transparent background.
	draw.Draw(img, img.Bounds(), image.Transparent, image.Point{}, draw.Src)

	cx, cy := iconSize/2, iconSize/2
	r := iconSize/2 - 4

	var fillColor, outlineColor color.Color
	var isIdle, doPulse bool

	switch state {
	case "idle":
		isIdle = true
		outlineColor = colorIdleOutline
		fillColor = colorIdleFill
	case "prefill":
		fillColor = colorPrefill
		outlineColor = colorPrefill
		doPulse = true
	case "thinking":
		fillColor = colorThinking
		outlineColor = colorThinking
		doPulse = true
	case "generating":
		fillColor = colorGenerating
		outlineColor = colorGenerating
		doPulse = true
	case "saving_kv":
		fillColor = colorSavingKV
		outlineColor = colorSavingKV
		doPulse = true
	case "error":
		fillColor = colorError
		outlineColor = colorError
		doPulse = true
	default:
		isIdle = true
		outlineColor = colorIdleOutline
		fillColor = colorIdleFill
	}

	if isIdle {
		// Thin green outline, no fill.
		drawCircle(img, cx, cy, r, outlineColor, 3)
	} else {
		// Filled circle with pulsing alpha.
		alpha := uint8(255)
		if doPulse && pulse > 0 {
			alpha = uint8(255 * pulse)
		}
		if fc, ok := fillColor.(color.RGBA); ok {
			fc.A = alpha
			drawCircle(img, cx, cy, r, fc, 0)
		}
		// Outline for visibility.
		drawCircle(img, cx, cy, r, outlineColor, 2)
	}

	// Thinking bubble (only for thinking state).
	if thinking {
		drawThinkingBubble(img, cx, cy, colorThinking)
	}

	// Encode as PNG.
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	enc.Encode(&buf, img)
	b := buf.Bytes()

	iconCacheMu.Lock()
	iconCache[cacheKey] = b
	iconCacheMu.Unlock()

	return b
}
