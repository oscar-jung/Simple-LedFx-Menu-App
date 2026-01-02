package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/getlantern/systray"
)

//go:embed icon.png
var iconData []byte

var (
	cmd     *exec.Cmd
	running bool
)

func log(msg string) {
	f, err := os.OpenFile("/tmp/ledfx_debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(time.Now().Format(time.RFC3339) + ": " + msg + "\n")
}

func main() {
	systray.Run(onReady, onExit)
}

func setupLogging() {
	log("PATH: " + os.Getenv("PATH"))
}

func onReady() {
	setupLogging()
	log("App started")
	systray.SetIcon(iconData)
	systray.SetTitle("LedFx")
	systray.SetTooltip("LedFx Controller")

	mStart := systray.AddMenuItem("Start LedFx", "Start the LedFx background process")
	mStop := systray.AddMenuItem("Stop LedFx", "Stop the LedFx background process")
	mOpen := systray.AddMenuItem("Open LedFx", "Open LedFx Web Interface")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit the application")

	mStop.Disable()
	mOpen.Disable()

	startLedFx(mStart, mStop, mOpen)

	go func() {
		for {
			select {
			case <-mStart.ClickedCh:
				startLedFx(mStart, mStop, mOpen)
			case <-mStop.ClickedCh:
				stopLedFx(mStart, mStop, mOpen)
			case <-mOpen.ClickedCh:
				openLedFx()
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {
	if running && cmd != nil {
		_ = cmd.Process.Kill()
	}
}

func startLedFx(mStart, mStop, mOpen *systray.MenuItem) {
	if running {
		return
	}

	cmd = exec.Command("/opt/homebrew/bin/ledfx")
	err := cmd.Start()
	if err != nil {
		log("Failed to start LedFx: " + err.Error())
		showError("Failed to start LedFx: " + err.Error())
		return
	}
	log("LedFx process started")

	running = true
	mStart.Disable()
	mStop.Enable()
	mOpen.Enable()

	go func() {
		_ = cmd.Wait()
		running = false
		mStart.Enable()
		mStop.Disable()
		mOpen.Disable()
		// Only show error if it exited unexpectedly and we didn't kill it intentionally?
		// For simplicity, we just reset the state.
		// If we wanted to detect crash vs manual stop, we'd need more logic.
	}()
}

func stopLedFx(mStart, mStop, mOpen *systray.MenuItem) {
	if !running || cmd == nil {
		return
	}

	err := cmd.Process.Signal(getKeySignal())

	if err != nil {
		_ = cmd.Process.Kill()
	}
}

func getKeySignal() os.Signal {
	return os.Interrupt
}

func openLedFx() {
	_ = exec.Command("open", "http://127.0.0.1:8888/").Start()
}

func showError(msg string) {
	script := fmt.Sprintf(`display dialog "%s" with title "LedFx Error" buttons {"OK"} default button "OK" icon stop`, msg)
	_ = exec.Command("osascript", "-e", script).Run()
}
