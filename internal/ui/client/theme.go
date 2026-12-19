package client

import (
	"image/color"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// AppUI — главное окно клиента JampD
type AppUI struct {
	app       *fyne.App
	window    fyne.Window
	tabView   *fyne.Container
	tabs      []*tabItem
	statusBar *widget.Label
	connectBtn *widget.Button
	disconnectBtn *widget.Button
}

// tabItem представляет одну вкладку
type tabItem struct {
	name    string
	content fyne.CanvasObject
}

// NewAppUI создает новое UI приложение
func NewAppUI() *AppUI {
	a := app.New()
	a.Settings().SetTheme(&darkTheme{})

	w := a.NewWindow("JampD — Encrypted Tunnel")
	w.SetIcon(theme.NetworkIcon())

	return &AppUI{
		app:    &a,
		window: w,
	}
}

// darkTheme — тёмная тема в стиле Windows 10/11
type darkTheme struct{}

func (t *darkTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{0x1e, 0x1e, 0x1e, 0xff}
	case theme.ColorNameButton:
		return color.NRGBA{0x00, 0x78, 0xd4, 0xff} // Windows blue
	case theme.ColorNameDisabled:
		return color.NRGBA{0x55, 0x55, 0x55, 0xff}
	case theme.ColorNameFocus:
		return color.NRGBA{0x00, 0x78, 0xd4, 0xff}
	case theme.ColorNameForeground:
		return color.NRGBA{0xee, 0xee, 0xee, 0xff}
	case theme.ColorNameHover:
		return color.NRGBA{0x10, 0x84, 0xdd, 0xff}
	case theme.ColorNameInput:
		return color.NRGBA{0x2d, 0x2d, 0x2d, 0xff}
	case theme.ColorNameMenuBackground:
		return color.NRGBA{0x1e, 0x1e, 0x1e, 0xff}
	case theme.ColorNamePressed:
		return color.NRGBA{0x00, 0x6b, 0xc0, 0xff}
	default:
		return theme.Light().Color(name, variant)
	}
}

func (t *darkTheme) Font(fyne.TextStyle, fyne.TextSizeVariant) fyne.Resource {
	return nil
}

func (t *darkTheme) Icons(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icons(name)
}

func (t *darkTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNameInlineIcon:
		return 20
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameLineHeight:
		return 16
	case theme.SizeNameMargin:
		return 8
	case theme.SizeNamePadding:
		return 12
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameHeadingText:
		return 24
	case theme.SizeNameSubHeadingText:
		return 18
	case theme.SizeNameStandardTextSize:
		return 14
	case theme.SizeNameSmallTextSize:
		return 12
	default:
		return theme.DefaultTheme().Size(name)
	}
}
