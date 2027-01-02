package windows

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"
)

func TestTerminal(t *testing.T) {
	command := Adapter{}.TerminalCommand(`C:\my app`, []string{`it's "so"; é`})
	if !slices.Equal(command[:6], []string{"wt.exe", "-d", `C:\my app`, "powershell.exe", "-NoExit", "-EncodedCommand"}) {
		t.Fatal(command)
	}
	raw, err := base64.StdEncoding.DecodeString(command[6])
	if err != nil {
		t.Fatal(err)
	}
	if script := strings.ReplaceAll(string(raw), "\x00", ""); script != `& claude 'it''s \"so\"; `+"\xe9'" {
		t.Fatalf("%q", script)
	}
}
