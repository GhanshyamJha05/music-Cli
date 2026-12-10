package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/GhanshyamJha05/music-Cli/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"
)

const appVersion = "1.2.0"

func init() {
	// Look in the application's executable directory so portable yt-dlp / ffmpeg
	// placed next to the binary are discovered automatically on any OS.
	var extraPaths []string
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		extraPaths = append(extraPaths, exeDir)
	}

	// On Windows, ensure Winget package and local tool paths are added to PATH
	// so users don't get "missing dependencies" if launched from a stale shell.
	if runtime.GOOS == "windows" {
		if userPath := os.Getenv("USERPROFILE"); userPath != "" {
			wingetDir := filepath.Join(userPath, "AppData", "Local", "Microsoft", "WinGet", "Packages")
			if entries, err := os.ReadDir(wingetDir); err == nil {
				for _, entry := range entries {
					if entry.IsDir() {
						full := filepath.Join(wingetDir, entry.Name())
						extraPaths = append(extraPaths, full)
						binDir := filepath.Join(full, "bin")
						if fi, err := os.Stat(binDir); err == nil && fi.IsDir() {
							extraPaths = append(extraPaths, binDir)
						}
						if subEntries, err := os.ReadDir(full); err == nil {
							for _, sub := range subEntries {
								if sub.IsDir() {
									subBin := filepath.Join(full, sub.Name(), "bin")
									if sfi, err := os.Stat(subBin); err == nil && sfi.IsDir() {
										extraPaths = append(extraPaths, subBin)
									}
								}
							}
						}
					}
				}
			}
		}
	}

	if len(extraPaths) > 0 {
		currentPath := os.Getenv("PATH")
		sep := string(os.PathListSeparator)
		os.Setenv("PATH", currentPath+sep+strings.Join(extraPaths, sep))
	}
}

func main() {
	showVersion := flag.Bool("version", false, "Print version and exit")
	noColor := flag.Bool("no-color", false, "Disable color output (also honors NO_COLOR and TERM=dumb)")
	asciiMode := flag.Bool("ascii", false, "Use ASCII-only borders and symbols (also honors MUSIC_ASCII=1)")
	reducedMotion := flag.Bool("reduced-motion", false, "Disable animations and spinners (also honors MUSIC_REDUCED_MOTION=1)")
	noMouse := flag.Bool("no-mouse", false, "Disable mouse capture")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "music-Cli v%s — Terminal Music Studio\n\n", appVersion)
		fmt.Fprintf(os.Stderr, "Usage:\n  music-Cli [flags]\n\nFlags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nEnvironment:\n")
		fmt.Fprintf(os.Stderr, "  NO_COLOR=1              Disable colors\n")
		fmt.Fprintf(os.Stderr, "  MUSIC_ASCII=1           Use ASCII borders and symbols\n")
		fmt.Fprintf(os.Stderr, "  MUSIC_REDUCED_MOTION=1  Disable visualizer & spinner animations\n")
	}
	flag.Parse()

	if *showVersion {
		fmt.Printf("music-Cli v%s\n", appVersion)
		return
	}

	if !isatty.IsTerminal(os.Stdout.Fd()) && !isatty.IsCygwinTerminal(os.Stdout.Fd()) {
		fmt.Fprintln(os.Stderr, "Error: music-Cli requires an interactive terminal (TTY). Run with --help for usage.")
		os.Exit(1)
	}

	app := ui.NewApp()
	app.ConfigureDisplay(*noColor, *asciiMode, *reducedMotion)

	opts := []tea.ProgramOption{tea.WithAltScreen()}
	if !*noMouse {
		opts = append(opts, tea.WithMouseCellMotion())
	}

	p := tea.NewProgram(app, opts...)
	app.SetProgram(p)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
