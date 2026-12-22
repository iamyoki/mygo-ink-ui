package vfx

import "math"

// bayer4Preamble provides shared Kage-compatible fmod and 4x4 Bayer threshold helpers.
const bayer4Preamble = `
func fmod(x float, y float) float {
	return x - y*floor(x/y)
}

func bayer4(x float, y float) float {
	xi := int(fmod(floor(x), 4.0))
	yi := int(fmod(floor(y), 4.0))
	if xi < 0 { xi = xi + 4 }
	if yi < 0 { yi = yi + 4 }
	idx := yi*4 + xi
	if idx == 0 { return 0.5 / 16.0 }
	if idx == 1 { return 8.5 / 16.0 }
	if idx == 2 { return 2.5 / 16.0 }
	if idx == 3 { return 10.5 / 16.0 }
	if idx == 4 { return 12.5 / 16.0 }
	if idx == 5 { return 4.5 / 16.0 }
	if idx == 6 { return 14.5 / 16.0 }
	if idx == 7 { return 6.5 / 16.0 }
	if idx == 8 { return 3.5 / 16.0 }
	if idx == 9 { return 11.5 / 16.0 }
	if idx == 10 { return 1.5 / 16.0 }
	if idx == 11 { return 9.5 / 16.0 }
	if idx == 12 { return 15.5 / 16.0 }
	if idx == 13 { return 7.5 / 16.0 }
	if idx == 14 { return 13.5 / 16.0 }
	return 5.5 / 16.0
}
`

// stylizeCoreBody expects uniforms Mode, CellSize, Strength, Levels, Saturation,
// Contrast, AngleRad, PaperColor, InkColor and a helper sampleAt(pos vec2, fallback vec3) vec3.
const stylizeCoreBody = `
func adjustColor(c vec3) vec3 {
	cc := clamp((c-vec3(0.5))*Contrast+vec3(0.5), vec3(0.0), vec3(1.0))
	lum := dot(cc, vec3(0.299, 0.587, 0.114))
	return clamp(mix(vec3(lum), cc, Saturation), vec3(0.0), vec3(1.0))
}

func stylizeCore(pos vec2, base vec3) vec3 {
	if Mode < 0.5 || Strength <= 0.005 {
		return base
	}
	cell := max(CellSize, 1.0)
	steps := max(Levels-1.0, 1.0)
	str := clamp(Strength, 0.0, 1.0)
	if Mode < 1.5 {
		gid := floor(pos / cell)
		samplePos := (gid + vec2(0.5)) * cell
		src := sampleAt(samplePos, base)
		th := bayer4(gid.x, gid.y)
		bias := (th - 0.5) * 0.94
		q := clamp(floor(src*steps+0.5+bias)/steps, vec3(0.0), vec3(1.0))
		return mix(base, q, str)
	}
	if Mode < 2.5 {
		pitch := max(cell*2.1, 2.2)
		ca := cos(AngleRad)
		sa := sin(AngleRad)
		rx := pos.x*ca - pos.y*sa
		ry := pos.x*sa + pos.y*ca
		cx := rx - pitch*floor(rx/pitch) - pitch*0.5
		cy := ry - pitch*floor(ry/pitch) - pitch*0.5
		cellX := (rx - cx)*ca + (ry - cy)*sa
		cellY := -(rx - cx)*sa + (ry - cy)*ca
		src := sampleAt(vec2(cellX, cellY), base)
		lum := dot(src, vec3(0.299, 0.587, 0.114))
		cov := clamp(1.0-lum, 0.0, 1.0)
		r := (pitch * 0.68) * sqrt(cov)
		aa := 0.55 / max(pixelScale(), 1.0)
		mask := 1.0 - smoothstep(r-aa, r+aa, sqrt(cx*cx+cy*cy))
		tint := clamp(floor(src*steps+0.5)/steps, vec3(0.0), vec3(1.0))
		dotInk := mix(InkColor.rgb, tint, 0.62)
		halftone := mix(PaperColor.rgb, dotInk, mask)
		return mix(base, halftone, str)
	}
	pitch := max(cell*2.4, 3.0)
	gid := floor(pos / pitch)
	center := (gid + vec2(0.5)) * pitch
	src := sampleAt(center, vec3(0.0))
	lum := dot(src, vec3(0.299, 0.587, 0.114))
	lScaled := clamp((lum-0.14)/0.78, 0.0, 1.0)
	r := (pitch * 0.45) * sqrt(lScaled)
	aa := 0.55 / max(pixelScale(), 1.0)
	mask := 0.0
	if lScaled > 0.03 {
		mask = 1.0 - smoothstep(r-aa, r+aa, length(pos-center))
	}
	dotCol := mix(PaperColor.rgb, src, clamp(Saturation*0.35, 0.0, 0.45))
	out := mix(InkColor.rgb, dotCol, mask)
	return mix(base, out, str)
}
`

func normalizeStylizeParams(cell, levels, contrast, angleDeg float32) (cellOut, levelsOut, contrastOut, rad float32) {
	cellOut = cell
	if cellOut <= 0 {
		cellOut = DefaultCellSize
	}
	levelsOut = levels
	if levelsOut < 2 {
		levelsOut = 2
	}
	contrastOut = contrast
	if contrastOut <= 0 {
		contrastOut = 1.0
	}
	deg := angleDeg
	if deg == 0 {
		deg = 10
	}
	rad = float32(float64(deg) * math.Pi / 180.0)
	return cellOut, levelsOut, contrastOut, rad
}
