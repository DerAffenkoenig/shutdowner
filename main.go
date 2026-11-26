// Shutdowner – fährt den Windows-PC nach einer wählbaren Zeit herunter.
package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

const createNoWindow = 0x08000000

type app struct {
	mw          *walk.MainWindow
	minutesEdit *walk.LineEdit
	countdown   *walk.Label
	status      *walk.Label
	cancelBtn   *walk.PushButton
	ticker      *time.Ticker
	stopTick    chan struct{}
	deadline    time.Time
}

// runShutdown ruft shutdown.exe ohne Konsolenfenster auf.
func runShutdown(args ...string) error {
	cmd := exec.Command("shutdown", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}

func (a *app) schedule(minutes int) {
	if minutes <= 0 {
		walk.MsgBox(a.mw, "Ungültige Eingabe", "Bitte eine Zahl größer als 0 eingeben.", walk.MsgBoxIconWarning)
		return
	}
	seconds := minutes * 60
	if seconds > 315359999 {
		walk.MsgBox(a.mw, "Ungültige Eingabe", "Die Zeit ist zu groß (max. ca. 10 Jahre).", walk.MsgBoxIconWarning)
		return
	}
	// Einen evtl. bereits geplanten Shutdown zuerst abbrechen.
	if a.ticker != nil {
		_ = runShutdown("/a")
		a.stopTicker()
	}
	if err := runShutdown("/s", "/t", strconv.Itoa(seconds)); err != nil {
		// Fehler 1190: Es ist bereits ein Shutdown geplant -> abbrechen und erneut versuchen.
		_ = runShutdown("/a")
		if err2 := runShutdown("/s", "/t", strconv.Itoa(seconds)); err2 != nil {
			walk.MsgBox(a.mw, "Fehler", "Shutdown konnte nicht geplant werden:\n"+err2.Error(), walk.MsgBoxIconError)
			return
		}
	}
	a.deadline = time.Now().Add(time.Duration(seconds) * time.Second)
	a.status.SetText("Herunterfahren geplant um " + a.deadline.Format("15:04:05") + " Uhr")
	a.cancelBtn.SetEnabled(true)
	a.updateCountdown()

	a.ticker = time.NewTicker(500 * time.Millisecond)
	a.stopTick = make(chan struct{})
	t, stop := a.ticker, a.stopTick
	go func() {
		for {
			select {
			case <-t.C:
				a.mw.Synchronize(a.updateCountdown)
			case <-stop:
				return
			}
		}
	}()
}

func (a *app) stopTicker() {
	if a.ticker != nil {
		a.ticker.Stop()
		close(a.stopTick)
		a.ticker = nil
	}
}

func (a *app) updateCountdown() {
	if a.ticker == nil && a.deadline.IsZero() {
		return
	}
	rem := time.Until(a.deadline)
	if rem < 0 {
		rem = 0
	}
	s := int(rem.Round(time.Second).Seconds())
	a.countdown.SetText(fmt.Sprintf("%02d:%02d:%02d", s/3600, (s%3600)/60, s%60))
}

func (a *app) cancel() {
	err := runShutdown("/a")
	a.stopTicker()
	a.deadline = time.Time{}
	a.countdown.SetText("--:--:--")
	a.cancelBtn.SetEnabled(false)
	if err != nil {
		a.status.SetText("Kein geplanter Shutdown aktiv.")
	} else {
		a.status.SetText("Herunterfahren abgebrochen.")
	}
}

func (a *app) custom() {
	txt := strings.TrimSpace(a.minutesEdit.Text())
	m, err := strconv.Atoi(txt)
	if err != nil {
		walk.MsgBox(a.mw, "Ungültige Eingabe", "Bitte eine ganze Zahl (Minuten) eingeben.", walk.MsgBoxIconWarning)
		return
	}
	a.schedule(m)
}

func main() {
	a := &app{}
	bigFont := Font{Family: "Segoe UI", PointSize: 28, Bold: true}
	font := Font{Family: "Segoe UI", PointSize: 10}

	err := MainWindow{
		AssignTo: &a.mw,
		Title:    "Shutdowner – PC-Abschalt-Timer",
		Size:     Size{Width: 420, Height: 330},
		MinSize:  Size{Width: 380, Height: 310},
		Font:     font,
		Layout:   VBox{Margins: Margins{Left: 14, Top: 14, Right: 14, Bottom: 14}, Spacing: 10},
		Children: []Widget{
			Label{Text: "PC herunterfahren in:"},
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					PushButton{Text: "1 Stunde", OnClicked: func() { a.schedule(60) }},
					PushButton{Text: "2 Stunden", OnClicked: func() { a.schedule(120) }},
					PushButton{Text: "3 Stunden", OnClicked: func() { a.schedule(180) }},
				},
			},
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					Label{Text: "Minuten:"},
					LineEdit{AssignTo: &a.minutesEdit, CueBanner: "z. B. 45",
						OnKeyDown: func(key walk.Key) {
							if key == walk.KeyReturn {
								a.custom()
							}
						}},
					PushButton{Text: "Starten", OnClicked: a.custom},
				},
			},
			Label{Text: "Verbleibende Zeit:"},
			Label{AssignTo: &a.countdown, Text: "--:--:--", Font: bigFont, TextAlignment: AlignCenter},
			Label{AssignTo: &a.status, Text: "Kein Shutdown geplant.", TextAlignment: AlignCenter},
			PushButton{AssignTo: &a.cancelBtn, Text: "Abbrechen", Enabled: false, OnClicked: a.cancel},
		},
	}.Create()
	if err != nil {
		walk.MsgBox(nil, "Fehler", err.Error(), walk.MsgBoxIconError)
		return
	}
	a.mw.Run()
	a.stopTicker()
}
