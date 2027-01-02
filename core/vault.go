// Package core is the part of Shard that is the same on every system: reading
// and changing the vault, and deciding what the views show.
package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"
)

const inboxDir = "00 Inbox"

// Home is the user's home folder.
func Home() string {
	home, _ := os.UserHomeDir()
	return home
}

// ExpandHome replaces a leading ~.
func ExpandHome(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		return filepath.Join(Home(), path[1:])
	}
	return path
}

func fromEnv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return filepath.Join(Home(), fallback)
}

func statePath(name string) (string, error) {
	folder := filepath.Join(fromEnv("XDG_STATE_HOME", ".local/state"), "shard")
	return filepath.Join(folder, name), os.MkdirAll(folder, 0o700)
}

// FindVault returns the first vault with an inbox. config is Obsidian's own list
// of vaults, which each system keeps elsewhere.
func FindVault(config string) (string, error) {
	if override := os.Getenv("SHARD_VAULT"); override != "" {
		return filepath.Clean(ExpandHome(override)), nil
	}
	var known struct {
		Vaults object `json:"vaults"`
	}
	if data, err := os.ReadFile(config); err == nil {
		_ = json.Unmarshal(data, &known)
	}
	for _, entry := range known.Vaults {
		var vault struct {
			Path string `json:"path"`
		}
		if json.Unmarshal(entry.value, &vault) != nil || vault.Path == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(vault.Path, inboxDir)); err == nil && info.IsDir() {
			return filepath.Clean(vault.Path), nil
		}
	}
	return "", Problem("No Obsidian vault with a '00 Inbox' folder was found. Set SHARD_VAULT.")
}

func noteURL(vault, target string) string {
	return "obsidian://open?vault=" + Quote(filepath.Base(vault)) + "&file=" + Quote(strings.TrimSuffix(target, ".md"))
}

// Quote escapes everything in a URL that could mean something, with %20 for a
// space, which url.QueryEscape does not do.
func Quote(text string) string {
	const hex = "0123456789ABCDEF"
	var out strings.Builder
	for _, b := range []byte(text) {
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.IndexByte("_.-~", b) >= 0 {
			out.WriteByte(b)
		} else {
			out.Write([]byte{'%', hex[b>>4], hex[b&15]})
		}
	}
	return out.String()
}

// withLock runs action while no other shard holds the same lock.
func withLock(name string, action func() error) error {
	path, err := statePath(name + ".lock")
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		return err
	}
	return action()
}

// readText refuses what is not UTF-8, because writing it back could damage it.
// It is a variable so that a test can change a note halfway through an edit.
var readText = func(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return "", Problemf("%s is not valid UTF-8 text, so it was left alone.", filepath.Base(path))
	}
	return string(data), nil
}

// writeText replaces a file in one step, so a reader never sees half of it.
func writeText(path, text string) (err error) {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".shard-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			temp.Close()
			os.Remove(temp.Name())
		}
	}()
	if _, err = temp.WriteString(text); err != nil {
		return err
	}
	if info, statErr := os.Stat(path); statErr == nil {
		if err = temp.Chmod(info.Mode().Perm()); err != nil {
			return err
		}
	}
	if err = temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

// editNote applies change to a note. Obsidian, Sync and agents write these files
// too, so it starts again if the file moved on in the meantime.
func editNote(path string, change func(text string) (string, error)) error {
	return withLock("vault", func() error {
		for range 5 {
			before, err := readText(path)
			if err != nil {
				return err
			}
			after, err := change(before)
			if err != nil || after == before {
				return err
			}
			now, err := readText(path)
			if err != nil {
				return err
			}
			if now == before {
				return writeText(path, after)
			}
		}
		return Problemf("%s keeps changing. Try again in a moment.", filepath.Base(path))
	})
}

func missing(err error) bool { return errors.Is(err, fs.ErrNotExist) }

// object is a JSON object that keeps its keys in order, for files that belong to
// another app.
type object []member

type member struct {
	key   string
	value json.RawMessage
}

func (o *object) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	start, err := decoder.Token()
	if err != nil {
		return err
	}
	*o = nil
	if start == nil {
		return nil
	}
	if start != json.Delim('{') {
		return errors.New("not a JSON object")
	}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return err
		}
		o.set(key.(string), value)
	}
	return nil
}

func (o object) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, entry := range o {
		if i > 0 {
			out.WriteByte(',')
		}
		key, err := Encode(entry.key)
		if err != nil {
			return nil, err
		}
		out.Write(key)
		out.WriteByte(':')
		out.Write(entry.value)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

func (o object) get(key string) json.RawMessage {
	for _, entry := range o {
		if entry.key == key {
			return entry.value
		}
	}
	return nil
}

func (o *object) set(key string, value json.RawMessage) {
	for i := range *o {
		if (*o)[i].key == key {
			(*o)[i].value = value
			return
		}
	}
	*o = append(*o, member{key, value})
}

func (o *object) remove(key string) {
	for i := range *o {
		if (*o)[i].key == key {
			*o = append((*o)[:i], (*o)[i+1:]...)
			return
		}
	}
}
