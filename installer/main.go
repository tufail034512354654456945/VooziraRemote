// VooziraRemote single-file installer.
// Double-click: installs VooziraRemote.exe into
// %LOCALAPPDATA%\Programs\VooziraRemote (no admin needed),
// creates Desktop + Start Menu shortcuts, an uninstaller and
// a Windows "Apps & features" entry, then launches the app.
// Run as Uninstall.exe (or with --uninstall) to remove it all.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Plain (uncompressed, unpacked) embedded payload: packed/self-extracting
// installers are a common antivirus false-positive trigger.
//
//go:embed payload.exe
var payloadExe []byte

const (
	appName    = "VooziraRemote"
	appVersion = "1.1"
	regKey     = `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\VooziraRemote`
)

func installDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(base, "Programs", appName)
}

func desktopDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Desktop")
}

func startMenuDir() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(base, "Microsoft", "Windows", "Start Menu", "Programs")
}

func run(name string, args ...string) {
	cmd := exec.Command(name, args...)
	_ = cmd.Run()
}

func makeShortcut(linkPath, target, workDir string) {
	ps := fmt.Sprintf(
		"$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');"+
			"$s.TargetPath='%s';$s.WorkingDirectory='%s';"+
			"$s.IconLocation='%s,0';$s.Description='Voozira Remote';$s.Save()",
		strings.ReplaceAll(linkPath, "'", "''"),
		strings.ReplaceAll(target, "'", "''"),
		strings.ReplaceAll(workDir, "'", "''"),
		strings.ReplaceAll(target, "'", "''"))
	run("powershell", "-NoProfile", "-NonInteractive", "-Command", ps)
}

func regAdd(name, value string) {
	run("reg", "add", regKey, "/v", name, "/t", "REG_SZ", "/d", value, "/f")
}

func killApp() {
	run("taskkill", "/IM", appName+".exe", "/F")
	time.Sleep(400 * time.Millisecond)
}

func install(silent bool) error {
	dir := installDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	killApp()

	// Write embedded app (plain payload, no packing).
	appPath := filepath.Join(dir, appName+".exe")
	if err := os.WriteFile(appPath, payloadExe, 0o755); err != nil {
		return err
	}

	// Uninstaller = copy of this setup file.
	self, err := os.Executable()
	if err == nil {
		if data, err := os.ReadFile(self); err == nil {
			_ = os.WriteFile(filepath.Join(dir, "Uninstall.exe"), data, 0o755)
		}
	}

	// Shortcuts: Desktop + Start Menu.
	makeShortcut(filepath.Join(desktopDir(), appName+".lnk"), appPath, dir)
	_ = os.MkdirAll(startMenuDir(), 0o755)
	makeShortcut(filepath.Join(startMenuDir(), appName+".lnk"), appPath, dir)

	// Apps & features entry.
	regAdd("DisplayName", "Voozira Remote")
	regAdd("DisplayVersion", appVersion)
	regAdd("Publisher", "Voozira")
	regAdd("InstallLocation", dir)
	regAdd("DisplayIcon", appPath)
	regAdd("UninstallString", `"`+filepath.Join(dir, "Uninstall.exe")+`"`)
	regAdd("NoModify", "1")
	regAdd("NoRepair", "1")

	fmt.Println("Voozira Remote install ho gaya:")
	fmt.Println(" ", dir)
	fmt.Println("Desktop aur Start Menu par shortcut ban gaya hai.")
	if !silent {
		fmt.Println("App khul raha hai...")
		cmd := exec.Command(appPath)
		cmd.Dir = dir
		_ = cmd.Start()
	}
	return nil
}

func uninstall(silent bool) error {
	dir := installDir()
	killApp()
	_ = os.Remove(filepath.Join(desktopDir(), appName+".lnk"))
	_ = os.Remove(filepath.Join(startMenuDir(), appName+".lnk"))
	run("reg", "delete", regKey, "/f")
	fmt.Println("Voozira Remote uninstall ho gaya.")
	// Delete install folder after this process exits (it may be running from there).
	script := fmt.Sprintf(`ping 127.0.0.1 -n 3 >nul & rmdir /s /q "%s"`, dir)
	cmd := exec.Command("cmd", "/C", script)
	_ = cmd.Start()
	return nil
}

func main() {
	silent := false
	uninst := false
	for _, a := range os.Args[1:] {
		switch strings.ToLower(a) {
		case "/s", "-s", "--silent", "/silent":
			silent = true
		case "--uninstall", "/uninstall", "-uninstall":
			uninst = true
		}
	}
	if self, err := os.Executable(); err == nil {
		if strings.Contains(strings.ToLower(filepath.Base(self)), "uninstall") {
			uninst = true
		}
	}
	var err error
	if uninst {
		err = uninstall(silent)
	} else {
		fmt.Println("Voozira Remote Setup")
		fmt.Println("--------------------")
		err = install(silent)
	}
	if err != nil {
		fmt.Println("Error:", err)
		if !silent {
			fmt.Println("Band karne ke liye Enter dabayein...")
			fmt.Scanln()
		}
		os.Exit(1)
	}
	if !silent {
		fmt.Println("Band karne ke liye Enter dabayein...")
		fmt.Scanln()
	}
}
