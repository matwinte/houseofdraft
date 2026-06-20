package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// dragonTheme is a black-and-red color scheme evoking House Targaryen:
// near-black backgrounds, parchment-toned text, and dragonfire-red accents.
// Anything not overridden here (fonts, icons, sizing) defers to Fyne's
// default dark theme.
type dragonTheme struct{}

var _ fyne.Theme = dragonTheme{}

func (dragonTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{R: 0x0c, G: 0x0a, B: 0x0a, A: 0xff}
	case theme.ColorNameForeground:
		return color.NRGBA{R: 0xed, G: 0xe6, B: 0xd6, A: 0xff}
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 0xb3, G: 0x21, B: 0x1e, A: 0xff}
	case theme.ColorNameButton:
		return color.NRGBA{R: 0x24, G: 0x16, B: 0x16, A: 0xff}
	case theme.ColorNameDisabledButton:
		return color.NRGBA{R: 0x2e, G: 0x24, B: 0x24, A: 0xff}
	case theme.ColorNameInputBackground:
		return color.NRGBA{R: 0x1b, G: 0x12, B: 0x12, A: 0xff}
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return color.NRGBA{R: 0x5c, G: 0x1f, B: 0x1f, A: 0xff}
	case theme.ColorNameHover:
		return color.NRGBA{R: 0xb3, G: 0x21, B: 0x1e, A: 0x40}
	case theme.ColorNameFocus, theme.ColorNameSelection:
		return color.NRGBA{R: 0xb3, G: 0x21, B: 0x1e, A: 0x73}
	case theme.ColorNameDisabled:
		return color.NRGBA{R: 0x7a, G: 0x72, B: 0x70, A: 0xff}
	case theme.ColorNamePlaceHolder:
		return color.NRGBA{R: 0x9c, G: 0x92, B: 0x90, A: 0xff}
	}
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}

func (dragonTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (dragonTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (dragonTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
