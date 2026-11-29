//go:build gui

// Loads fonts and defines GUI presentation defaults.
// Dependencies: github.com/ebitenui/ebitenui/image, github.com/ebitenui/ebitenui/widget, github.com/hajimehoshi/ebiten/v2.
package gui

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/color"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	ebitentext "github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

//go:embed DejaVuSans.ttf
var dejavuSansTTF []byte

// BackgroundARGB exposes the renderer's opaque background to native hosts.
func BackgroundARGB() int64 {
	return int64(backgroundColor.A)<<24 | int64(backgroundColor.R)<<16 | int64(backgroundColor.G)<<8 | int64(backgroundColor.B)
}

func createUITheme() *widget.Theme {
	theme := widget.Theme{}

	facePtr := createTextFace(14)

	// Define colors from existing definitions
	bgColor := color.RGBA{R: 15, G: 18, B: 28, A: 255}
	panelBgColor := color.RGBA{R: 25, G: 30, B: 46, A: 255}
	accentColor := color.RGBA{R: 62, G: 96, B: 150, A: 255}
	textColor := color.RGBA{R: 220, G: 220, B: 220, A: 255}
	disabledTextColor := color.RGBA{R: 148, G: 160, B: 184, A: 255}
	borderColor := color.RGBA{R: 40, G: 45, B: 60, A: 255}

	// EbitenUI uses this default to allocate separate text colors for each button.
	// Without it a filename status override mutates the shared button palette.
	theme.DefaultTextColor = textColor

	// Button styles
	buttonBgColor := color.RGBA{R: 45, G: 55, B: 78, A: 255}
	theme.ButtonTheme = &widget.ButtonParams{
		Image: &widget.ButtonImage{
			Idle:     image.NewNineSliceColor(buttonBgColor),
			Hover:    image.NewNineSliceColor(accentColor),
			Pressed:  image.NewNineSliceColor(accentColor),
			Disabled: image.NewNineSliceColor(bgColor),
		},
		TextColor: &widget.ButtonTextColor{
			Idle:     textColor,
			Hover:    textColor,
			Pressed:  textColor,
			Disabled: disabledTextColor,
		},
		TextFace:    facePtr,
		TextPadding: &widget.Insets{Left: 16, Right: 16, Top: 8, Bottom: 8},
	}

	// TabBook styles
	tabSpacing := 4
	contentSpacing := 8
	theme.TabbookTheme = &widget.TabBookParams{
		TabButton: &widget.ButtonParams{
			Image: &widget.ButtonImage{
				Idle:     image.NewNineSliceColor(bgColor),
				Hover:    image.NewNineSliceColor(panelBgColor),
				Pressed:  image.NewNineSliceColor(accentColor),
				Disabled: image.NewNineSliceColor(bgColor),
			},
			TextColor: &widget.ButtonTextColor{
				Idle:     textColor,
				Hover:    textColor,
				Pressed:  textColor,
				Disabled: disabledTextColor,
			},
			TextFace:    facePtr,
			TextPadding: &widget.Insets{Left: 12, Right: 12, Top: 8, Bottom: 8},
		},
		TabSpacing:     &tabSpacing,
		ContentSpacing: &contentSpacing,
		ContentPadding: &widget.Insets{Left: 0, Right: 0, Top: 8, Bottom: 0},
	}

	// Panel styles
	theme.PanelTheme = &widget.PanelParams{
		BackgroundImage: image.NewNineSliceColor(panelBgColor),
	}
	theme.LabelTheme = &widget.LabelParams{
		Color: &widget.LabelColor{
			Idle:     textColor,
			Disabled: disabledTextColor,
		},
		Face:    facePtr,
		Padding: &widget.Insets{Left: 8, Right: 8, Top: 8, Bottom: 8},
	}

	theme.SliderTheme = &widget.SliderParams{
		TrackImage: &widget.SliderTrackImage{
			Idle:  image.NewNineSliceColor(borderColor),
			Hover: image.NewNineSliceColor(borderColor),
		},
		HandleImage: &widget.ButtonImage{
			Idle:     image.NewNineSliceColor(accentColor),
			Hover:    image.NewNineSliceColor(textColor),
			Pressed:  image.NewNineSliceColor(textColor),
			Disabled: image.NewNineSliceColor(disabledTextColor),
		},
		TrackPadding: &widget.Insets{Left: 2, Right: 2, Top: 2, Bottom: 2},
	}

	theme.CheckboxTheme = &widget.CheckboxParams{
		Image: &widget.CheckboxImage{
			Unchecked: checkboxIndicator(false),
			Checked:   checkboxIndicator(true),
		},
		Label: &widget.LabelParams{
			Color: &widget.LabelColor{
				Idle:     textColor,
				Disabled: disabledTextColor,
			},
			Face:    facePtr,
			Padding: &widget.Insets{Left: 8, Right: 8, Top: 8, Bottom: 8},
		},
	}

	return &theme
}

func createTextFace(size float64) *ebitentext.Face {
	return fontFace(dejavuSansTTF, size)
}

func fontFace(data []byte, size float64) *ebitentext.Face {
	var face ebitentext.Face
	source, err := ebitentext.NewGoTextFaceSource(bytes.NewReader(data))
	if err == nil {
		face = &ebitentext.GoTextFace{
			Source: source,
			Size:   size,
		}
	} else {
		// Fallback to basic font if loading fails
		face = ebitentext.NewGoXFace(basicfont.Face7x13)
	}
	return &face
}

func tabButtonImage() *widget.ButtonImage {
	idle := color.RGBA{R: 45, G: 55, B: 78, A: 255}
	hover := color.RGBA{R: 54, G: 67, B: 93, A: 255}
	selected := color.RGBA{R: 62, G: 96, B: 150, A: 255}
	return &widget.ButtonImage{
		Idle:     image.NewNineSliceColor(idle),
		Hover:    image.NewNineSliceColor(hover),
		Pressed:  image.NewNineSliceColor(selected),
		Disabled: image.NewNineSliceColor(color.RGBA{R: 15, G: 18, B: 28, A: 255}),
	}
}

func selectorColor(value string) color.RGBA {
	var red, green, blue uint8
	{
		_, err := fmt.Sscanf(value, "#%02x%02x%02x", &red, &green, &blue)
		if err != nil {
			return mutedTextColor
		}
	}
	return color.RGBA{R: red, G: green, B: blue, A: 255}
}

func selectorButtonImage(value string) *widget.ButtonImage {
	border := selectorColor(value)
	makeSlice := func(fill color.Color) *image.NineSlice {
		canvas := ebiten.NewImage(3, 3)
		canvas.Fill(border)
		canvas.Set(1, 1, fill)
		return image.NewNineSliceSimple(canvas, 1, 1)
	}
	return &widget.ButtonImage{
		Idle:     makeSlice(panelColor),
		Hover:    makeSlice(color.RGBA{R: 38, G: 46, B: 67, A: 255}),
		Pressed:  makeSlice(activeTabColor),
		Disabled: makeSlice(backgroundColor),
	}
}

func chatSendImage() *widget.ButtonImage {
	const side = 2*pttBorderWidth + 1
	slice := func(fill color.Color) *image.NineSlice {
		canvas := ebiten.NewImage(side, side)
		canvas.Fill(pttBorder)
		canvas.Set(pttBorderWidth, pttBorderWidth, fill)
		return image.NewNineSliceBorder(canvas, pttBorderWidth)
	}
	idle := slice(pttIdle)
	return &widget.ButtonImage{Idle: idle, Disabled: idle, Hover: slice(activeTabColor), Pressed: slice(pttActive)}
}

func createScrollContainerImage() *widget.ScrollContainerImage {
	return &widget.ScrollContainerImage{
		Idle: image.NewNineSliceColor(color.RGBA{0, 0, 0, 0}),
		Mask: image.NewNineSliceColor(color.RGBA{255, 255, 255, 255}),
	}
}

func (g *Game) diffText(c *widget.Container, report string) {
	var face ebitentext.Face = ebitentext.NewGoXFace(basicfont.Face7x13)
	var block strings.Builder
	var tint color.Color
	flush := func() {
		if block.Len() > 0 {
			c.AddChild(widget.NewText(widget.TextOpts.Text(strings.TrimSuffix(block.String(), "\n"), &face, tint), widget.TextOpts.MaxWidth(float64(max(100, g.detailPanePreferredWidth()-48)))))
			block.Reset()
		}
	}
	for line := range strings.SplitSeq(report, "\n") {
		var next color.Color = color.White
		if strings.HasPrefix(line, "+") {
			next = color.RGBA{133, 219, 164, 255}
		}
		if strings.HasPrefix(line, "-") {
			next = color.RGBA{255, 158, 153, 255}
		}
		if next != tint {
			flush()
			tint = next
		}
		block.WriteString(line)
		block.WriteByte('\n')
	}
	flush()
}

func checkboxIndicator(checked bool) *image.NineSlice {
	canvas := ebiten.NewImage(24, 44)
	vector.StrokeRect(canvas, 2, 12, 20, 20, 2, mutedTextColor, true)
	if checked {
		vector.FillRect(canvas, 3, 13, 18, 18, activeTabColor, false)
		vector.StrokeLine(canvas, 5, 21, 10, 26, 3, color.White, true)
		vector.StrokeLine(canvas, 10, 26, 19, 17, 3, color.White, true)
	}
	return image.NewFixedNineSlice(canvas)
}
