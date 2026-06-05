package diagnostics

import (
	"os/exec"
	"strings"
	"unicode/utf16"
)

type CommandRunner func(command string, args ...string) ([]byte, error)

func RunCommand(command string, args ...string) ([]byte, error) {
	return exec.Command(command, args...).CombinedOutput()
}

func commandCheck(key, command string, args []string, pass string) map[string]any {
	return commandCheckWithRunner(key, command, args, pass, RunCommand)
}

func commandCheckWithRunner(key, command string, args []string, pass string, run CommandRunner) map[string]any {
	output, err := run(command, args...)
	if err != nil {
		return map[string]any{"key": key, "status": "warning", "severity": "warning", "message": command + " unavailable or not configured", "raw": map[string]any{"error": err.Error()}}
	}
	text := truncateText(CommandOutputString(output), 300)
	return map[string]any{"key": key, "status": "passing", "severity": "info", "message": pass, "raw": map[string]any{"output": text}}
}

func CommandOutputString(raw []byte) string {
	if len(raw) >= 2 && raw[0] == 0xff && raw[1] == 0xfe {
		return strings.TrimSpace(decodeUTF16LE(raw[2:]))
	}
	zeros := 0
	for _, b := range raw {
		if b == 0 {
			zeros++
		}
	}
	if zeros > len(raw)/4 {
		return strings.TrimSpace(decodeUTF16LE(raw))
	}
	return strings.TrimSpace(string(raw))
}

func decodeUTF16LE(raw []byte) string {
	words := make([]uint16, 0, len(raw)/2)
	for i := 0; i+1 < len(raw); i += 2 {
		words = append(words, uint16(raw[i])|uint16(raw[i+1])<<8)
	}
	return string(utf16.Decode(words))
}

func truncateText(text string, limit int) string {
	text = strings.TrimSpace(text)
	if len(text) > limit {
		return text[:limit]
	}
	return text
}
