package mobile

import (
    "fmt"
    "os/exec"
    "strings"
    "time"
)

type Controller struct {
    termuxPath string
}

func NewController(termuxPath string) *Controller {
    return &Controller{
        termuxPath: termuxPath,
    }
}

func (m *Controller) OpenApp(packageName string) string {
    cmd := exec.Command("am", "start", "-n", packageName)
    if err := cmd.Run(); err != nil {
        cmd = exec.Command("termux-am", "start", "-n", packageName)
        if err := cmd.Run(); err != nil {
            return fmt.Sprintf("❌ Gagal buka %s: %v", packageName, err)
        }
    }
    return fmt.Sprintf("✅ Membuka %s", packageName)
}

func (m *Controller) Tap(x, y int) string {
    cmd := exec.Command("input", "tap", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y))
    if err := cmd.Run(); err != nil {
        return fmt.Sprintf("❌ Tap gagal: %v", err)
    }
    return fmt.Sprintf("✅ Tap di (%d, %d)", x, y)
}

func (m *Controller) Swipe(x1, y1, x2, y2, duration int) string {
    cmd := exec.Command("input", "swipe",
        fmt.Sprintf("%d", x1), fmt.Sprintf("%d", y1),
        fmt.Sprintf("%d", x2), fmt.Sprintf("%d", y2),
        fmt.Sprintf("%d", duration))
    if err := cmd.Run(); err != nil {
        return fmt.Sprintf("❌ Swipe gagal: %v", err)
    }
    return fmt.Sprintf("✅ Swipe dari (%d,%d) ke (%d,%d)", x1, y1, x2, y2)
}

func (m *Controller) Screenshot() string {
    filename := fmt.Sprintf("/sdcard/hiraclaw_%d.png", time.Now().Unix())
    cmd := exec.Command("screencap", "-p", filename)
    if err := cmd.Run(); err != nil {
        return fmt.Sprintf("❌ Screenshot gagal: %v", err)
    }
    return fmt.Sprintf("📸 Screenshot: %s", filename)
}

func (m *Controller) SendText(text string) string {
    text = strings.ReplaceAll(text, " ", "%s")
    text = strings.ReplaceAll(text, "'", "\\'")
    cmd := exec.Command("input", "text", text)
    if err := cmd.Run(); err != nil {
        return fmt.Sprintf("❌ Kirim teks gagal: %v", err)
    }
    return fmt.Sprintf("✅ Teks terkirim: %s", text)
}

func (m *Controller) PressBack() string {
    cmd := exec.Command("input", "keyevent", "KEYCODE_BACK")
    if err := cmd.Run(); err != nil {
        return fmt.Sprintf("❌ Back gagal: %v", err)
    }
    return "✅ Tombol back ditekan"
}

func (m *Controller) PressHome() string {
    cmd := exec.Command("input", "keyevent", "KEYCODE_HOME")
    if err := cmd.Run(); err != nil {
        return fmt.Sprintf("❌ Home gagal: %v", err)
    }
    return "✅ Tombol home ditekan"
}

func (m *Controller) GetInstalledApps() []string {
    cmd := exec.Command("pm", "list", "packages")
    output, err := cmd.Output()
    if err != nil {
        return []string{"Gagal mengambil daftar apps"}
    }
    lines := strings.Split(string(output), "\n")
    var apps []string
    for _, line := range lines {
        if strings.HasPrefix(line, "package:") {
            app := strings.TrimPrefix(line, "package:")
            apps = append(apps, app)
        }
    }
    return apps
}