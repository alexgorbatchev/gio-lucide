package lucide

import (
	"image/color"
	"strconv"
	"strings"
	"unicode"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
)

// FromPath creates an Icon dynamically at runtime from an SVG path "d" attribute string.
func FromPath(name string, d string) *Icon {
	return &Icon{
		Name:        name,
		StrokeWidth: 2.0,
		DrawFn: func(gtx layout.Context, scale, strokeWidth float32, c color.NRGBA) {
			var p clip.Path
			p.Begin(gtx.Ops)

			tokens := tokenizePath(d)
			var curX, curY float32
			var startX, startY float32

			i := 0
			for i < len(tokens) {
				cmd := tokens[i]
				i++

				switch cmd {
				case "M":
					if i+1 < len(tokens) {
						curX = parseF(tokens[i])
						curY = parseF(tokens[i+1])
						startX, startY = curX, curY
						p.MoveTo(f32.Point{X: curX * scale, Y: curY * scale})
						i += 2
						for i+1 < len(tokens) && isNumber(tokens[i]) {
							curX = parseF(tokens[i])
							curY = parseF(tokens[i+1])
							p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
							i += 2
						}
					}
				case "m":
					if i+1 < len(tokens) {
						curX += parseF(tokens[i])
						curY += parseF(tokens[i+1])
						startX, startY = curX, curY
						p.MoveTo(f32.Point{X: curX * scale, Y: curY * scale})
						i += 2
						for i+1 < len(tokens) && isNumber(tokens[i]) {
							curX += parseF(tokens[i])
							curY += parseF(tokens[i+1])
							p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
							i += 2
						}
					}
				case "L":
					for i+1 < len(tokens) && isNumber(tokens[i]) {
						curX = parseF(tokens[i])
						curY = parseF(tokens[i+1])
						p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
						i += 2
					}
				case "l":
					for i+1 < len(tokens) && isNumber(tokens[i]) {
						curX += parseF(tokens[i])
						curY += parseF(tokens[i+1])
						p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
						i += 2
					}
				case "H":
					for i < len(tokens) && isNumber(tokens[i]) {
						curX = parseF(tokens[i])
						p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
						i++
					}
				case "h":
					for i < len(tokens) && isNumber(tokens[i]) {
						curX += parseF(tokens[i])
						p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
						i++
					}
				case "V":
					for i < len(tokens) && isNumber(tokens[i]) {
						curY = parseF(tokens[i])
						p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
						i++
					}
				case "v":
					for i < len(tokens) && isNumber(tokens[i]) {
						curY += parseF(tokens[i])
						p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
						i++
					}
				case "C":
					for i+5 < len(tokens) && isNumber(tokens[i]) {
						x1 := parseF(tokens[i])
						y1 := parseF(tokens[i+1])
						x2 := parseF(tokens[i+2])
						y2 := parseF(tokens[i+3])
						curX = parseF(tokens[i+4])
						curY = parseF(tokens[i+5])
						p.CubeTo(f32.Point{X: x1 * scale, Y: y1 * scale}, f32.Point{X: x2 * scale, Y: y2 * scale}, f32.Point{X: curX * scale, Y: curY * scale})
						i += 6
					}
				case "c":
					for i+5 < len(tokens) && isNumber(tokens[i]) {
						x1 := curX + parseF(tokens[i])
						y1 := curY + parseF(tokens[i+1])
						x2 := curX + parseF(tokens[i+2])
						y2 := curY + parseF(tokens[i+3])
						curX += parseF(tokens[i+4])
						curY += parseF(tokens[i+5])
						p.CubeTo(f32.Point{X: x1 * scale, Y: y1 * scale}, f32.Point{X: x2 * scale, Y: y2 * scale}, f32.Point{X: curX * scale, Y: curY * scale})
						i += 6
					}
				case "Q":
					for i+3 < len(tokens) && isNumber(tokens[i]) {
						x1 := parseF(tokens[i])
						y1 := parseF(tokens[i+1])
						curX = parseF(tokens[i+2])
						curY = parseF(tokens[i+3])
						p.QuadTo(f32.Point{X: x1 * scale, Y: y1 * scale}, f32.Point{X: curX * scale, Y: curY * scale})
						i += 4
					}
				case "q":
					for i+3 < len(tokens) && isNumber(tokens[i]) {
						x1 := curX + parseF(tokens[i])
						y1 := curY + parseF(tokens[i+1])
						curX += parseF(tokens[i+2])
						curY += parseF(tokens[i+3])
						p.QuadTo(f32.Point{X: x1 * scale, Y: y1 * scale}, f32.Point{X: curX * scale, Y: curY * scale})
						i += 4
					}
				case "Z", "z":
					p.Close()
					curX, curY = startX, startY
				case "A", "a":
					if i+6 < len(tokens) {
						if cmd == "A" {
							curX = parseF(tokens[i+5])
							curY = parseF(tokens[i+6])
						} else {
							curX += parseF(tokens[i+5])
							curY += parseF(tokens[i+6])
						}
						p.LineTo(f32.Point{X: curX * scale, Y: curY * scale})
						i += 7
					}
				}
			}

			DrawStrokePath(gtx, p.End(), strokeWidth, c)
		},
	}
}

func parseF(v any) float32 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return float32(val)
	case string:
		f, _ := strconv.ParseFloat(val, 32)
		return float32(f)
	}
	return 0
}

func tokenizePath(d string) []string {
	var tokens []string
	var cur strings.Builder

	for i := 0; i < len(d); i++ {
		ch := d[i]
		if unicode.IsLetter(rune(ch)) {
			if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
			tokens = append(tokens, string(ch))
		} else if ch == '-' || ch == '.' || unicode.IsDigit(rune(ch)) {
			if ch == '-' && cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
			cur.WriteByte(ch)
		} else if ch == ',' || unicode.IsSpace(rune(ch)) {
			if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
		}
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}
	return tokens
}

func isNumber(s string) bool {
	if len(s) == 0 {
		return false
	}
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}
