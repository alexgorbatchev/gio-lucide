# `gio-lucide`

Native Go vector icon library for [Gio](https://gioui.org) bringing the complete 1,700+ [Lucide](https://lucide.dev) icon set directly to immediate-mode GPU rendering.

## Features
- **1,777 Lucide Icons:** Complete vector bindings generated directly from official Lucide icon nodes.
- **Immediate-Mode GPU Rendering:** Icons render via `gioui.org/op/clip` vector path operations without raster textures or CPU bitmaps.
- **Resolution-Independent Scaling:** Scale icons to any size (`LayoutSize(gtx, unit.Dp(32), color)`) with crisp vector curves.
- **Zero Frame Allocations:** Fast, allocation-free vector path generation on the 60/120 FPS render loop.
- **Tree-Shaking:** Go's compiler linker only includes the specific icons used in your application into the final binary.
- **Dynamic Path Parser:** Create custom icons at runtime from SVG `d="..."` paths (`lucide.FromPath(name, d)`).

## Installation

```bash
go get github.com/alexgorbatchev/gio-lucide
```

## Quick Start

```go
package main

import (
    "image/color"
    "gioui.org/layout"
    "gioui.org/unit"
    "github.com/alexgorbatchev/gio-lucide"
)

func renderIcons(gtx layout.Context) layout.Dimensions {
    white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

    // Default 24dp layout
    lucide.Check.Layout(gtx, white)

    // Custom size layout (e.g. 32dp)
    lucide.SlidersHorizontal.LayoutSize(gtx, unit.Dp(32), white)

    // Custom configuration with stroke width
    return lucide.Search.LayoutConfig(gtx, lucide.Config{
        Size:        unit.Dp(48),
        Color:       white,
        StrokeWidth: 3.0,
    })
}
```

## Commands

```bash
just test      # Run unit test suite
just vet       # Run static analysis
just generate  # Regenerate icons from upstream Lucide
```
