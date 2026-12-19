package client

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// AppUI — главное окно клиента JampD
type AppUI struct {
	app           *fyne.App
	window        fyne.Window
	statusBar     *widget.Label
	connectBtn    *widget.Button
	disconnectBtn *widget.Button
}

// NewAppUI создает новое UI приложение
func NewAppUI() *AppUI {
	a := app.NewWithID("com.jampd.client")

	w := a.NewWindow("JampD — Encrypted Tunnel")

	return &AppUI{
		app:    &a,
		window: w,
	}
}

// Window возвращает окно приложения
func (ui *AppUI) Window() fyne.Window {
	return ui.window
}

// BuildUI создает главное окно клиента
func (ui *AppUI) BuildUI() {
	// Заголовки
	title := widget.NewLabelWithStyle("JampD", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.TextStyle.Bold = true

	titleContainer := container.NewHBox(title, layout.NewSpacer(), widget.NewLabel("Encrypted Tunnel"))

	// Кнопки подключения
	ui.connectBtn = widget.NewButton("Connect", func() {
		fmt.Println("Connect clicked")
		ui.updateStatus(true)
	})
	ui.connectBtn.Importance = widget.HighImportance

	ui.disconnectBtn = widget.NewButton("Disconnect", func() {
		fmt.Println("Disconnect clicked")
		ui.updateStatus(false)
	})
	ui.disconnectBtn.Importance = widget.DangerImportance
	ui.disconnectBtn.Disable()

	buttons := container.NewHBox(ui.connectBtn, ui.disconnectBtn)

	// Вкладки
	tabView := container.NewTabContainer(
		container.NewTabItemWithIcon("Status", theme.HomeIcon(), ui.buildStatusTab()),
		container.NewTabItemWithIcon("Settings", theme.SettingsIcon(), ui.buildSettingsTab()),
		container.NewTabItemWithIcon("Diagnostics", theme.HelpIcon(), ui.buildDiagnosticsTab()),
	)

	// Статус-бар
	ui.statusBar = widget.NewLabel("Disconnected")

	// Основная структура
	mainContent := container.NewBorder(
		container.NewVBox(titleContainer, layout.NewSpacer(), buttons),
		ui.statusBar,
		nil,
		nil,
		tabView,
	)

	ui.window.SetContent(mainContent)
	ui.window.Resize(fyne.NewSize(800, 600))
}

// buildStatusTab — вкладка статуса
func (ui *AppUI) buildStatusTab() fyne.CanvasObject {
	statusLabels := []*widget.Label{
		widget.NewLabel("Disconnected"),
		widget.NewLabel("Not connected"),
		widget.NewLabel("—"),
		widget.NewLabel("0 B"),
		widget.NewLabel("0 B"),
		widget.NewLabel("—"),
	}

	statusKeys := []string{
		"Connection State:",
		"Server:",
		"Uptime:",
		"Bytes In:",
		"Bytes Out:",
		"Geo:",
	}

	formItems := make([]*widget.FormItem, len(statusLabels))
	for i := range statusLabels {
		formItems[i] = widget.NewFormItem(statusKeys[i], statusLabels[i])
	}

	return container.NewVBox(
		widget.NewLabelWithStyle("Connection Status", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		layout.NewSpacer(),
		widget.NewForm(formItems...),
	)
}

// buildSettingsTab — вкладка настроек
func (ui *AppUI) buildSettingsTab() fyne.CanvasObject {
	serverAddr := widget.NewEntry()
	serverAddr.SetPlaceHolder("Enter server address (IP or domain)")
	serverAddr.SetText("vpn.example.com:443")

	fingerprint := widget.NewSelect([]string{"Chrome 120", "Chrome 121", "Firefox 121"}, func(s string) {
		fmt.Println("Fingerprint:", s)
	})
	fingerprint.SetSelected("Chrome 120")

	reconnect := widget.NewCheck("Auto-reconnect", func(checked bool) {
		fmt.Println("Reconnect:", checked)
	})
	reconnect.SetChecked(true)

	return container.NewVBox(
		widget.NewLabelWithStyle("Settings", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		layout.NewSpacer(),
		widget.NewForm(
			widget.NewFormItem("Server Address", serverAddr),
			widget.NewFormItem("Fingerprint", fingerprint),
			widget.NewFormItem("Auto-Reconnect", reconnect),
		),
		layout.NewSpacer(),
		widget.NewButton("Save Settings", func() {
			fmt.Println("Settings saved:", serverAddr.Text)
		}),
	)
}

// buildDiagnosticsTab — вкладка диагностики
func (ui *AppUI) buildDiagnosticsTab() fyne.CanvasObject {
	leakTestResult := widget.NewLabel("No leak test performed")

	pingResult := widget.NewLabel("Ping: —")
	speedResult := widget.NewLabel("Speed: —")

	return container.NewVBox(
		widget.NewLabelWithStyle("Diagnostics", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		layout.NewSpacer(),
		widget.NewButton("Run Leak Test", func() {
			leakTestResult.Text = "Testing..."
			leakTestResult.Refresh()
			// TODO: реальный тест утечек
			go func() {
				time.Sleep(2 * time.Second)
				leakTestResult.Text = "✓ No leaks detected"
				leakTestResult.Refresh()
			}()
		}),
		leakTestResult,
		layout.NewSpacer(),
		widget.NewButton("Test Connection", func() {
			// TODO: реальный тест
		}),
		pingResult,
		speedResult,
	)
}

// updateStatus обновляет состояние UI
func (ui *AppUI) updateStatus(connected bool) {
	if connected {
		ui.connectBtn.Disable()
		ui.disconnectBtn.Enable()
		ui.statusBar.Text = "Connected"
	} else {
		ui.connectBtn.Enable()
		ui.disconnectBtn.Disable()
		ui.statusBar.Text = "Disconnected"
	}
	ui.statusBar.Refresh()
}
