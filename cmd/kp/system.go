package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"unicode/utf16"
)

// TODO: check what has not been tried yet. On macOS, submitting works on both
// AtCoder and Codeforces.
//   - Linux: copying with wl-copy, xclip and xsel, and opening the browser.
//     Tests and samples passed in a container.
//   - Windows: everything. It has only been cross-compiled.
//   - WSL: copying with clip.exe, and opening the browser.
//   - Codeforces: samples from Competitive Companion (only simulated).
//   - Codeforces EDU (/edu/course/...): not supported. Its submit URL differs,
//     and the public API did not return an EDU submission.

// clipboardCommands lists the commands that can set the clipboard on goos, in
// the order to try them.
func clipboardCommands(goos string, wayland bool) [][]string {
	switch goos {
	case "darwin":
		return [][]string{{"pbcopy"}}
	case "windows":
		return [][]string{{"clip.exe"}}
	}
	x11 := [][]string{{"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	if wayland {
		x11 = append([][]string{{"wl-copy"}}, x11...)
	}
	// clip.exe is there under WSL.
	return append(x11, []string{"clip.exe"})
}

// utf16LE encodes s with a byte order mark. clip.exe would read anything else
// in the local code page and garble non-ASCII comments.
func utf16LE(s string) []byte {
	b := []byte{0xff, 0xfe}
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return b
}

// copyToClipboard uses the first clipboard command that works.
func copyToClipboard(text string) error {
	var errs []error
	for _, c := range clipboardCommands(runtime.GOOS, os.Getenv("WAYLAND_DISPLAY") != "") {
		input := []byte(text)
		if c[0] == "clip.exe" {
			input = utf16LE(text)
		}
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Stdin = bytes.NewReader(input)
		// pbcopy needs a UTF-8 locale for non-ASCII text.
		cmd.Env = append(os.Environ(), "LANG=en_US.UTF-8")
		err := cmd.Run()
		if err == nil {
			return nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", c[0], err))
	}
	return errors.Join(errs...)
}

// openCommand returns the command that opens url in the browser.
func openCommand(goos, url string) []string {
	switch goos {
	case "darwin":
		return []string{"open", url}
	case "windows":
		// Unlike "cmd /c start", this does not interpret & in the URL.
		return []string{"rundll32", "url.dll,FileProtocolHandler", url}
	}
	return []string{"xdg-open", url}
}

func openBrowser(url string) error {
	c := openCommand(runtime.GOOS, url)
	return exec.Command(c[0], c[1:]...).Run()
}
