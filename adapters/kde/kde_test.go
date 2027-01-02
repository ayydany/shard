package kde

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ayydany/shard/core"
)

func TestRing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	folder := t.TempDir()
	typed := filepath.Join(folder, "typed")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + typed + "'\necho snooze\n"
	if err := os.WriteFile(filepath.Join(folder, "notify-send"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+":"+os.Getenv("PATH"))
	answer, err := Adapter{}.Ring("Task for 15:30", "-Fish & <chips>")
	if err != nil || answer != core.AnswerSnooze {
		t.Fatal(answer, err)
	}
	text, _ := os.ReadFile(typed)
	if !strings.HasSuffix(string(text), "--\nTask for 15:30\n-Fish &amp; &lt;chips&gt;\n") {
		t.Fatal(string(text))
	}
}
