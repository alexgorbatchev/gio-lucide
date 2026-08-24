package lucide_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/alexgorbatchev/gio-lucide"
)

func TestStandardIconsLayout(t *testing.T) {
	c := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	icons := []*lucide.Icon{
		lucide.Check,
		lucide.ChevronDown,
		lucide.ChevronRight,
		lucide.Search,
		lucide.CircleAlert,
		lucide.Play,
		lucide.Pause,
		lucide.SlidersHorizontal,
		lucide.Volume2,
		lucide.Sparkles,
		lucide.Settings,
		lucide.User,
		lucide.Folder,
		lucide.File,
		lucide.Trash2,
	}

	for _, ic := range icons {
		if ic == nil {
			t.Fatalf("expected non-nil icon")
		}
		ops := new(op.Ops)
		gtx := layout.Context{
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(48, 48)),
		}

		dims := ic.Layout(gtx, c)
		if dims.Size.X != 24 || dims.Size.Y != 24 {
			t.Errorf("icon %s default size: expected 24x24, got %v", ic.Name, dims.Size)
		}
	}
}

func TestIconCustomSize(t *testing.T) {
	c := color.NRGBA{R: 250, G: 250, B: 250, A: 255}
	ic := lucide.Check

	ops := new(op.Ops)
	gtx := layout.Context{
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(100, 100)),
	}

	dims := ic.LayoutSize(gtx, unit.Dp(32), c)
	if dims.Size.X != 32 || dims.Size.Y != 32 {
		t.Errorf("expected 32x32 dimensions, got %v", dims.Size)
	}
}

func TestIconCustomConfig(t *testing.T) {
	c := color.NRGBA{R: 239, G: 68, B: 68, A: 255}
	ic := lucide.CircleAlert

	ops := new(op.Ops)
	gtx := layout.Context{
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(100, 100)),
	}

	dims := ic.LayoutConfig(gtx, lucide.Config{
		Size:        unit.Dp(48),
		Color:       c,
		StrokeWidth: 3.0,
	})
	if dims.Size.X != 48 || dims.Size.Y != 48 {
		t.Errorf("expected 48x48 dimensions, got %v", dims.Size)
	}
}

func TestDynamicFromPath(t *testing.T) {
	c := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	ic := lucide.FromPath("custom-check", "M20 6 9 17l-5-5")
	if ic == nil {
		t.Fatalf("expected non-nil dynamic icon")
	}

	ops := new(op.Ops)
	gtx := layout.Context{
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(50, 50)),
	}

	dims := ic.Layout(gtx, c)
	if dims.Size.X != 24 || dims.Size.Y != 24 {
		t.Errorf("expected 24x24 dimensions, got %v", dims.Size)
	}
}

func TestVectorDrawingPrimitives(t *testing.T) {
	c := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	ops := new(op.Ops)
	gtx := layout.Context{
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(100, 100)),
	}

	lucide.DrawLine(gtx, 0, 0, 24, 24, 1.0, 2.0, c)
	lucide.DrawCircle(gtx, 12, 12, 10, 1.0, 2.0, c)
	lucide.DrawRect(gtx, 2, 2, 20, 20, 4, 4, 1.0, 2.0, c)
	lucide.DrawRect(gtx, 2, 2, 20, 20, 0, 0, 1.0, 2.0, c)

	pts := []f32.Point{{X: 4, Y: 12}, {X: 9, Y: 17}, {X: 20, Y: 6}}
	lucide.DrawPolyline(gtx, pts, 1.0, 2.0, c)
	lucide.DrawPolygon(gtx, pts, 1.0, 2.0, c)
}
