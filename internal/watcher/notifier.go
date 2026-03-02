package watcher

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
)

type Notifier struct {
	enabled bool
}

func NewNotifier(enabled bool) *Notifier {
	return &Notifier{
		enabled: enabled,
	}
}

func (n *Notifier) Notify(result *AnalysisResult) {
	if !n.enabled {
		return
	}

	title := "WhyFlaky: Flaky Test Detected"
	message := fmt.Sprintf("%s: %d patterns found (%d high confidence)",
		filepath.Base(result.FilePath),
		result.PatternCount,
		result.HighConfidence)

	n.sendNotification(title, message)
}

func (n *Notifier) sendNotification(title, message string) {
	switch runtime.GOOS {
	case "darwin":
		n.sendMacNotification(title, message)
	case "linux":
		n.sendLinuxNotification(title, message)
	case "windows":
		n.sendWindowsNotification(title, message)
	}
}

func (n *Notifier) sendMacNotification(title, message string) {
	script := fmt.Sprintf(`display notification "%s" with title "%s"`, message, title)
	_ = exec.Command("osascript", "-e", script).Run()
}

func (n *Notifier) sendLinuxNotification(title, message string) {
	_ = exec.Command("notify-send", title, message).Run()
}

func (n *Notifier) sendWindowsNotification(title, message string) {
	script := fmt.Sprintf(`$notify = New-Object System.Windows.Forms.NotifyIcon; $notify.Icon = [System.Drawing.SystemIcons]::Information; $notify.Visible = $True; $notify.ShowBalloonTip(5000, "%s", "%s", [System.Windows.Forms.ToolTipIcon]::Info)`, title, message)
	_ = exec.Command("powershell", "-Command", script).Run()
}