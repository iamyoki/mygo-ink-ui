package vfx

import "math"

// HalftoneStyle selects the rendering behavior of the Halftone effect family.
type HalftoneStyle float32

const (
	// HalftoneLattice is the classic rotated dot screen whose dot size follows tone.
	HalftoneLattice HalftoneStyle = iota
	// HalftoneFused is a denser lattice whose dots merge into solid ink in dark tones.
	HalftoneFused
	// HalftoneStipple is a stochastic noise-dot field with glow-like tonal falloff.
	HalftoneStipple
)

// inkScreenPreamble is the shared Kage-compatible ink-screen shader core used by
// every VFX effect: 4x4 Bayer thresholding, deterministic hashing/noise, lattice
// halftone geometry, and dot masks. Image, Filter, Gradient, Shadow and Texture
// all embed this one source so their screen math cannot drift apart.
const inkScreenPreamble = `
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

func hash12(p vec2) float {
	p3 := fract(vec3(p.x, p.y, p.x) * 0.1031)
	p3 = p3 + dot(p3, vec3(p3.y, p3.z, p3.x) + 33.33)
	return fract((p3.x + p3.y) * p3.z)
}

func hash21(p vec2) float {
	p = fract(p * vec2(123.34, 456.21))
	p = p + dot(p, p + 45.32)
	return fract(p.x * p.y)
}

func vnoise(p vec2) float {
	i := floor(p)
	f := fract(p)
	u := f * f * (3.0 - 2.0*f)
	return mix(
		mix(hash21(i), hash21(i + vec2(1.0, 0.0)), u.x),
		mix(hash21(i + vec2(0.0, 1.0)), hash21(i + vec2(1.0, 1.0)), u.x),
		u.y,
	)
}

func fbm(p vec2) float {
	return 0.56*vnoise(p) + 0.44*vnoise(p*1.92 + vec2(7.1, 3.3))
}

func ign(gid vec2) float {
	return fract(52.9829189 * fract(dot(gid, vec2(0.06711056, 0.00583715))))
}

func rot2(p vec2, a float) vec2 {
	ca := cos(a)
	sa := sin(a)
	return vec2(p.x*ca - p.y*sa, p.x*sa + p.y*ca)
}

// halftoneLattice returns (distance to dot center, center.x, center.y, per-cell random).
func halftoneLattice(pos vec2, pitch float, ang float, jitter float, seed float) vec4 {
	p := max(pitch, 1.0)
	rp := rot2(pos, ang)
	g := floor(rp / p)
	j := clamp(jitter, 0.0, 0.85)
	n1 := hash21(g + vec2(seed, 2.3))
	n2 := hash21(g + vec2(5.9, seed + 1.3))
	off := (vec2(n1, n2) - vec2(0.5)) * j
	cr := (g + vec2(0.5) + off) * p
	d := rp - cr
	cw := rot2(cr, -ang)
	return vec4(length(d), cw.x, cw.y, hash21(g + vec2(11.3, seed)))
}

func dotMask(dist float, radius float, aa float) float {
	return 1.0 - smoothstep(radius-aa, radius+aa, dist)
}

// screenDotMask turns a lattice cell into a dot mask for Lattice (0), Fused (1),
// or Stipple/glow-noise (2) halftone styles.
func screenDotMask(lat vec4, pos vec2, pitch float, coverage float, style float, seed float, aa float) float {
	cov := clamp(coverage, 0.0, 1.0)
	if cov <= 0.004 {
		return 0.0
	}
	center := vec2(lat.y, lat.z)
	if style < 0.5 {
		// Cap the lattice dot radius below half the pitch so even full-coverage
		// highlights keep a clean dark gap between neighbouring circles.
		return dotMask(lat.x, pitch*0.42*sqrt(cov), aa)
	}
	if style < 1.5 {
		return dotMask(lat.x, pitch*0.70*sqrt(cov), aa)
	}
	n := vnoise(center / max(pitch, 1.0) * 1.6 + vec2(seed*2.3, seed*1.1))
	presence := clamp((cov*1.55 + n*0.34 - lat.w*0.42) * 2.0, 0.0, 1.0)
	r := pitch * (0.16 + 0.36*n) * sqrt(presence)
	return dotMask(length(pos - center), r, aa*1.25)
}
`

// stylizeCoreBody expects uniforms Mode, CellSize, Strength, Levels, Saturation,
// Contrast, AngleRad, HalftoneStyle, Jitter, Seed, PaperColor, InkColor and a helper
// sampleAt(pos vec2, fallback vec3) vec3.
const stylizeCoreBody = `
func adjustColor(c vec3) vec3 {
	cc := clamp((c-vec3(0.5))*Contrast+vec3(0.5), vec3(0.0), vec3(1.0))
	lum := dot(cc, vec3(0.299, 0.587, 0.114))
	return clamp(mix(vec3(lum), cc, Saturation), vec3(0.0), vec3(1.0))
}

func inkCoverage(lum float) float {
	paperLum := dot(PaperColor.rgb, vec3(0.299, 0.587, 0.114))
	inkLum := dot(InkColor.rgb, vec3(0.299, 0.587, 0.114))
	den := inkLum - paperLum
	cov := clamp(1.0-lum, 0.0, 1.0)
	if abs(den) >= 0.04 {
		cov = clamp((lum-paperLum)/den, 0.0, 1.0)
	}
	th := clamp(Threshold, 0.0, 0.92)
	return clamp((cov-th)/max(1.0-th, 0.001), 0.0, 1.0)
}

func stylizeCore(pos vec2, base vec3) vec3 {
	if Mode < 0.5 || Strength <= 0.005 {
		return base
	}
	cell := max(CellSize, 0.5)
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
	pitch := max(cell*1.85, 1.6)
	aa := 0.55 / max(pixelScale(), 1.0)
	jit := Jitter
	if HalftoneStyle >= 1.5 {
		jit = max(Jitter, 0.82)
	} else if HalftoneStyle >= 0.5 {
		jit = Jitter * 0.62
	}
	lat := halftoneLattice(pos, pitch, AngleRad, jit, Seed)
	src := sampleAt(vec2(lat.y, lat.z), base)
	lum := dot(src, vec3(0.299, 0.587, 0.114))
	cov := inkCoverage(lum)
	mask := screenDotMask(lat, pos, pitch, cov, HalftoneStyle, Seed, aa)
	style := HalftoneStyle
	if style < 0.5 {
		tint := clamp(floor(src*steps+0.5)/steps, vec3(0.0), vec3(1.0))
		dotInk := mix(InkColor.rgb, tint, 0.58)
		half := mix(PaperColor.rgb, dotInk, mask)
		return mix(base, half, str)
	}
	if style < 1.5 {
		tint := clamp(floor(src*steps+0.5)/steps, vec3(0.0), vec3(1.0))
		dotInk := mix(InkColor.rgb, tint, 0.42)
		half := mix(PaperColor.rgb, dotInk, mask)
		return mix(base, half, str)
	}
	glow := mix(PaperColor.rgb, src, 0.70)
	dotInk := mix(InkColor.rgb, glow, 0.88)
	stipple := mix(PaperColor.rgb, dotInk, mask)
	return mix(base, stipple, str)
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
	if deg < 0 {
		deg = 0
	}
	rad = float32(float64(deg) * math.Pi / 180.0)
	return cellOut, levelsOut, contrastOut, rad
}
