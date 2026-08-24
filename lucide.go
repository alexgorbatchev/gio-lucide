/*
Package lucide provides native Go and Gio (gioui.org) vector bindings for the complete
1,700+ Lucide icon set (https://lucide.dev).

All icons are rendered directly on the GPU using Gio's immediate-mode vector pipeline
(gioui.org/op/clip) with resolution-independent scaling, customizable stroke widths,
and zero per-frame allocations.
*/
package lucide

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// Icon represents a resolution-independent 2D vector icon from the Lucide icon set.
type Icon struct {
	Name        string
	StrokeWidth float32
	DrawFn      func(gtx layout.Context, scale float32, strokeWidth float32, c color.NRGBA)
}

// Config represents rendering configuration for an Icon.
type Config struct {
	Size        unit.Dp
	Color       color.NRGBA
	StrokeWidth float32
}

// Layout renders the icon with standard 24dp size and specified color.
func (ic *Icon) Layout(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	return ic.LayoutSize(gtx, unit.Dp(24), c)
}

// LayoutSize renders the icon scaled to the specified Dp size.
func (ic *Icon) LayoutSize(gtx layout.Context, size unit.Dp, c color.NRGBA) layout.Dimensions {
	return ic.LayoutConfig(gtx, Config{
		Size:  size,
		Color: c,
	})
}

// LayoutConfig renders the icon with full configuration parameters.
func (ic *Icon) LayoutConfig(gtx layout.Context, cfg Config) layout.Dimensions {
	if cfg.Size <= 0 {
		cfg.Size = unit.Dp(24)
	}
	if cfg.StrokeWidth <= 0 {
		if ic.StrokeWidth > 0 {
			cfg.StrokeWidth = ic.StrokeWidth
		} else {
			cfg.StrokeWidth = 2.0
		}
	}

	sizePx := gtx.Dp(cfg.Size)
	if sizePx <= 0 {
		sizePx = 24
	}

	scale := float32(sizePx) / 24.0
	actualStrokeWidth := cfg.StrokeWidth * scale
	if actualStrokeWidth < 1.0 {
		actualStrokeWidth = 1.0
	}

	size := image.Pt(sizePx, sizePx)
	gtx.Constraints = layout.Exact(size)

	if ic.DrawFn != nil && cfg.Color.A > 0 {
		ic.DrawFn(gtx, scale, actualStrokeWidth, cfg.Color)
	}

	return layout.Dimensions{Size: size}
}

// DrawStrokePath safely draws a stroked clip path on the graphics context.
func DrawStrokePath(gtx layout.Context, path clip.PathSpec, strokeWidth float32, c color.NRGBA) {
	if strokeWidth <= 0 || c.A == 0 {
		return
	}
	stroke := clip.Stroke{
		Path:  path,
		Width: strokeWidth,
	}
	cl := stroke.Op().Push(gtx.Ops)
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	cl.Pop()
}

// DrawLine draws a stroked line between two 24x24 vector coordinates.
func DrawLine(gtx layout.Context, x1, y1, x2, y2 float32, scale, strokeWidth float32, c color.NRGBA) {
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Point{X: x1 * scale, Y: y1 * scale})
	p.LineTo(f32.Point{X: x2 * scale, Y: y2 * scale})
	DrawStrokePath(gtx, p.End(), strokeWidth, c)
}

// DrawCircle draws a stroked circle at 24x24 vector coordinates.
func DrawCircle(gtx layout.Context, cx, cy, r float32, scale, strokeWidth float32, c color.NRGBA) {
	min := image.Pt(int((cx-r)*scale), int((cy-r)*scale))
	max := image.Pt(int((cx+r)*scale), int((cy+r)*scale))
	rect := image.Rectangle{Min: min, Max: max}
	el := clip.Ellipse(rect)
	DrawStrokePath(gtx, el.Path(gtx.Ops), strokeWidth, c)
}

// DrawRect draws a stroked rectangle (optionally rounded) at 24x24 vector coordinates.
func DrawRect(gtx layout.Context, x, y, w, h, rx, ry float32, scale, strokeWidth float32, c color.NRGBA) {
	min := image.Pt(int(x*scale), int(y*scale))
	max := image.Pt(int((x+w)*scale), int((y+h)*scale))
	rect := image.Rectangle{Min: min, Max: max}

	if rx > 0 || ry > 0 {
		radiusPx := int(rx * scale)
		if radiusPx <= 0 {
			radiusPx = 1
		}
		rr := clip.UniformRRect(rect, radiusPx)
		DrawStrokePath(gtx, rr.Path(gtx.Ops), strokeWidth, c)
	} else {
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Point{X: x * scale, Y: y * scale})
		p.LineTo(f32.Point{X: (x + w) * scale, Y: y * scale})
		p.LineTo(f32.Point{X: (x + w) * scale, Y: (y + h) * scale})
		p.LineTo(f32.Point{X: x * scale, Y: (y + h) * scale})
		p.Close()
		DrawStrokePath(gtx, p.End(), strokeWidth, c)
	}
}

// DrawPolyline draws an open connected series of line segments.
func DrawPolyline(gtx layout.Context, points []f32.Point, scale, strokeWidth float32, c color.NRGBA) {
	if len(points) < 2 {
		return
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Point{X: points[0].X * scale, Y: points[0].Y * scale})
	for i := 1; i < len(points); i++ {
		p.LineTo(f32.Point{X: points[i].X * scale, Y: points[i].Y * scale})
	}
	DrawStrokePath(gtx, p.End(), strokeWidth, c)
}

// DrawPolygon draws a closed polygonal series of line segments.
func DrawPolygon(gtx layout.Context, points []f32.Point, scale, strokeWidth float32, c color.NRGBA) {
	if len(points) < 2 {
		return
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Point{X: points[0].X * scale, Y: points[0].Y * scale})
	for i := 1; i < len(points); i++ {
		p.LineTo(f32.Point{X: points[i].X * scale, Y: points[i].Y * scale})
	}
	p.Close()
	DrawStrokePath(gtx, p.End(), strokeWidth, c)
}
