// Command genicon generates a crisp 1024x1024 RGBA PNG macOS squircle icon
// for SnapNote packaging. Supports an optional -in <source.png/jpg> image
// or renders the built-in obsidian-slate + viewfinder & note-card icon.
// Usage: go run ./scripts/genicon -out resources/icon.png
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	inPath := flag.String("in", "", "optional input JPEG/PNG image path to crop & mask into a 1024x1024 squircle PNG")
	outPath := flag.String("out", "resources/icon.png", "output 1024x1024 RGBA PNG path")
	cropMargin := flag.Float64("crop", 0.08, "outer margin fraction to trim when masking -in image")
	flag.Parse()

	const size = 1024
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))

	if *inPath != "" {
		f, err := os.Open(*inPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open input: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		src, _, err := image.Decode(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "decode input: %v\n", err)
			os.Exit(1)
		}
		maskInputIcon(dst, src, size, *cropMargin)
	} else {
		renderDefaultIcon(dst, size)
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}
	out, err := os.Create(*outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create output: %v\n", err)
		os.Exit(1)
	}
	defer out.Close()
	if err := png.Encode(out, dst); err != nil {
		fmt.Fprintf(os.Stderr, "encode png: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Generated %s (%dx%d RGBA PNG)\n", *outPath, size, size)
}

func renderDefaultIcon(dst *image.NRGBA, size int) {
	const pad = 48.0
	inner := float64(size) - 2*pad
	cx, cy := float64(size)/2, float64(size)/2
	half := inner / 2

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			alpha := squircleAlpha(fx, fy, cx, cy, half)
			if alpha <= 0 {
				continue
			}

			// Obsidian-slate diagonal gradient with subtle top-right cobalt glow.
			u := (fx - pad) / inner
			v := (fy - pad) / inner
			t := clamp(0.45*u+0.55*v, 0, 1)
			r := lerp(29, 17, t)
			g := lerp(35, 21, t)
			b := lerp(46, 30, t)

			gd := math.Hypot(u-0.70, v-0.28)
			glow := math.Exp(-gd * gd * 5.5)
			r += glow * 28
			g += glow * 58
			b += glow * 108

			// Subtle bevel rim near squircle edge.
			rimDist := squircleDist(fx, fy, cx, cy, half)
			if rimDist > 0.94 && rimDist < 1.0 {
				rim := 1.0 - math.Abs(rimDist-0.97)/0.03
				r += rim * 36
				g += rim * 46
				b += rim * 64
			}

			// Four viewfinder crop corners representing "Snap".
			const (
				c0 = 0.21
				c1 = 0.79
				cl = 0.13
			)
			dCorners := math.Min(
				math.Min(
					math.Min(segDist(u, v, c0, c0, c0+cl, c0), segDist(u, v, c0, c0, c0, c0+cl)),
					math.Min(segDist(u, v, c1, c0, c1-cl, c0), segDist(u, v, c1, c0, c1, c0+cl)),
				),
				math.Min(
					math.Min(segDist(u, v, c0, c1, c0+cl, c1), segDist(u, v, c0, c1, c0, c1-cl)),
					math.Min(segDist(u, v, c1, c1, c1-cl, c1), segDist(u, v, c1, c1, c1, c1-cl)),
				),
			)
			cornerCov := smoothCoverage(dCorners, 0.025, 0.004)
			if cornerCov > 0 {
				r = lerp(r, 106, cornerCov)
				g = lerp(g, 169, cornerCov)
				b = lerp(b, 255, cornerCov)
			}

			// Three clean note lines inside the viewfinder representing "Note".
			dLine1 := segDist(u, v, 0.34, 0.39, 0.66, 0.39)
			dLine2 := segDist(u, v, 0.34, 0.51, 0.62, 0.51)
			dLine3 := segDist(u, v, 0.34, 0.63, 0.52, 0.63)
			lineCov := smoothCoverage(math.Min(dLine1, math.Min(dLine2, dLine3)), 0.026, 0.004)
			if lineCov > 0 {
				r = lerp(r, 236, lineCov)
				g = lerp(g, 241, lineCov)
				b = lerp(b, 249, lineCov)
			}

			// Emerald accent shutter dot at bottom-right of note lines.
			dotDist := math.Hypot(u-0.63, v-0.63)
			dotCov := smoothCoverage(dotDist, 0.044, 0.004)
			if dotCov > 0 {
				r = lerp(r, 115, dotCov)
				g = lerp(g, 201, dotCov)
				b = lerp(b, 145, dotCov)
			}

			dst.SetNRGBA(x, y, color.NRGBA{
				R: clampByte(r),
				G: clampByte(g),
				B: clampByte(b),
				A: clampByte(alpha * 255),
			})
		}
	}
}

func maskInputIcon(dst *image.NRGBA, src image.Image, size int, cropMargin float64) {
	sb := src.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	x0 := float64(sb.Min.X) + sw*cropMargin
	y0 := float64(sb.Min.Y) + sh*cropMargin
	cw := sw * (1 - 2*cropMargin)
	ch := sh * (1 - 2*cropMargin)

	const pad = 48.0
	inner := float64(size) - 2*pad
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			alpha := squircleAlpha(float64(x)+0.5, float64(y)+0.5, float64(size)/2, float64(size)/2, inner/2)
			if alpha <= 0 {
				continue
			}
			u := clamp((float64(x)-pad)/inner, 0, 1)
			v := clamp((float64(y)-pad)/inner, 0, 1)
			c := sampleBilinear(src, x0+u*cw, y0+v*ch)
			c.A = clampByte(float64(c.A) * alpha)
			dst.SetNRGBA(x, y, c)
		}
	}
}

func squircleDist(x, y, cx, cy, half float64) float64 {
	dx := math.Abs(x-cx) / half
	dy := math.Abs(y-cy) / half
	const n = 4.6
	return math.Pow(math.Pow(dx, n)+math.Pow(dy, n), 1.0/n)
}

func squircleAlpha(x, y, cx, cy, half float64) float64 {
	d := squircleDist(x, y, cx, cy, half)
	edge := (1.0 - d) * half
	if edge >= 1.5 {
		return 1.0
	}
	if edge <= -1.5 {
		return 0.0
	}
	return (edge + 1.5) / 3.0
}

func segDist(px, py, ax, ay, bx, by float64) float64 {
	abx, aby := bx-ax, by-ay
	apx, apy := px-ax, py-ay
	denom := abx*abx + aby*aby
	if denom == 0 {
		return math.Hypot(apx, apy)
	}
	t := clamp((apx*abx+apy*aby)/denom, 0, 1)
	return math.Hypot(px-(ax+t*abx), py-(ay+t*aby))
}

func smoothCoverage(dist, radius, aa float64) float64 {
	edge := radius - dist
	if edge >= aa {
		return 1
	}
	if edge <= -aa {
		return 0
	}
	return (edge + aa) / (2 * aa)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func sampleBilinear(img image.Image, fx, fy float64) color.NRGBA {
	b := img.Bounds()
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	x1, y1 := x0+1, y0+1
	tx, ty := fx-float64(x0), fy-float64(y0)
	cl := func(v, lo, hi int) int {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	x0, x1 = cl(x0, b.Min.X, b.Max.X-1), cl(x1, b.Min.X, b.Max.X-1)
	y0, y1 = cl(y0, b.Min.Y, b.Max.Y-1), cl(y1, b.Min.Y, b.Max.Y-1)
	c00 := color.NRGBAModel.Convert(img.At(x0, y0)).(color.NRGBA)
	c10 := color.NRGBAModel.Convert(img.At(x1, y0)).(color.NRGBA)
	c01 := color.NRGBAModel.Convert(img.At(x0, y1)).(color.NRGBA)
	c11 := color.NRGBAModel.Convert(img.At(x1, y1)).(color.NRGBA)
	blend := func(v00, v10, v01, v11 uint8) uint8 {
		top := lerp(float64(v00), float64(v10), tx)
		bot := lerp(float64(v01), float64(v11), tx)
		return clampByte(lerp(top, bot, ty))
	}
	return color.NRGBA{
		R: blend(c00.R, c10.R, c01.R, c11.R),
		G: blend(c00.G, c10.G, c01.G, c11.G),
		B: blend(c00.B, c10.B, c01.B, c11.B),
		A: blend(c00.A, c10.A, c01.A, c11.A),
	}
}
