package core

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Version is the release that this is, such as v1.2.3. The release build sets it,
// and it is empty in a build from a checkout, which never looks for updates.
var Version string

// UpdateEvery is how long an answer about the newest release counts.
const UpdateEvery = 6 * time.Hour

const (
	latestRelease = "https://api.github.com/repos/ayydany/shard/releases/latest"
	largestUpdate = 500 << 20
)

// updateState has the newest release that was seen, and when it was asked for.
type updateState struct {
	Checked float64 `json:"checked"`
	Latest  string  `json:"latest"`
}

func readUpdateState() (state updateState, file string, err error) {
	file, err = statePath("update.json")
	if err != nil {
		return state, file, err
	}
	if data, err := os.ReadFile(file); err != nil || json.Unmarshal(data, &state) != nil {
		state = updateState{}
	}
	return state, file, nil
}

func changeUpdateState(change func(state *updateState)) error {
	return withLock("update", func() error {
		state, file, err := readUpdateState()
		if err != nil {
			return err
		}
		change(&state)
		data, err := Encode(state)
		if err != nil {
			return err
		}
		return writeText(file, string(data))
	})
}

// AvailableUpdate returns the version of a newer release, if one was seen. It
// never goes online.
func AvailableUpdate() string {
	state, _, err := readUpdateState()
	if err != nil || !newer(state.Latest, Version) {
		return ""
	}
	return state.Latest
}

// TakeUpdateCheck returns whether it is time to look for a release. Only one of
// those who ask is told so, and the others wait for its answer.
func TakeUpdateCheck(now time.Time) bool {
	if Version == "" {
		return false
	}
	recent := func(state updateState) bool {
		age := float64(now.Unix()) - state.Checked
		return age >= 0 && age < UpdateEvery.Seconds()
	}
	// Most calls end here, without the lock.
	if state, _, err := readUpdateState(); err != nil || recent(state) {
		return false
	}
	mine := false
	err := changeUpdateState(func(state *updateState) {
		if !recent(*state) {
			mine, state.Checked = true, float64(now.Unix())
		}
	})
	return err == nil && mine
}

// Release is a version on GitHub, with its downloads.
type Release struct {
	Version string `json:"tag_name"`
	Assets  []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// Newer returns whether this release is newer than the running version.
func (r Release) Newer() bool { return newer(r.Version, Version) }

func releaseURL() string {
	// The tests have a server of their own.
	if url := os.Getenv("SHARD_RELEASE_URL"); url != "" {
		return url
	}
	return latestRelease
}

// LatestRelease asks GitHub, and remembers the version for AvailableUpdate.
func LatestRelease() (release Release, err error) {
	if Version == "" {
		return release, Problem("This Shard was built from a checkout, so update it there: git pull && ./install.sh")
	}
	data, err := fetch(releaseURL(), 1<<20, 20*time.Second)
	if err != nil {
		return release, err
	}
	if err := json.Unmarshal(data, &release); err != nil || !newer(release.Version, "v0.0.0") {
		return release, Problem("GitHub's answer about the latest release made no sense.")
	}
	return release, changeUpdateState(func(state *updateState) { state.Latest = release.Version })
}

// Download unpacks one of the downloads into an empty folder, after checking that
// it arrived as it was released.
func (r Release) Download(name, folder string) error {
	for _, asset := range r.Assets {
		if asset.Name != name {
			continue
		}
		data, err := fetch(asset.URL, largestUpdate, 15*time.Minute)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		if asset.Digest != "sha256:"+hex.EncodeToString(sum[:]) {
			return Problemf("The download of %s is damaged, so nothing was installed.", r.Version)
		}
		if err := os.RemoveAll(folder); err != nil {
			return err
		}
		if err := os.MkdirAll(folder, 0o700); err != nil {
			return err
		}
		// A root refuses names that lead out of the folder.
		root, err := os.OpenRoot(folder)
		if err != nil {
			return err
		}
		defer root.Close()
		if strings.HasSuffix(name, ".zip") {
			return unzip(data, root)
		}
		return untar(data, root)
	}
	return Problemf("%s has no download called %s.", r.Version, name)
}

func fetch(url string, most int64, patience time.Duration) ([]byte, error) {
	client := http.Client{Timeout: patience}
	answer, err := client.Get(url)
	if err != nil {
		return nil, Problemf("GitHub could not be reached: %v", errors.Unwrap(err))
	}
	defer answer.Body.Close()
	if answer.StatusCode != http.StatusOK {
		return nil, Problemf("GitHub answered with %s.", answer.Status)
	}
	data, err := io.ReadAll(io.LimitReader(answer.Body, most+1))
	if err != nil {
		return nil, Problemf("The download stopped: %v", err)
	}
	if int64(len(data)) > most {
		return nil, Problem("The download is larger than it should be.")
	}
	return data, nil
}

func untar(data []byte, root *os.Root) error {
	unpacked, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	for files := tar.NewReader(unpacked); ; {
		file, err := files.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := unpack(root, file.Name, file.FileInfo(), files); err != nil {
			return err
		}
	}
}

func unzip(data []byte, root *os.Root) error {
	files, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, file := range files.File {
		from, err := file.Open()
		if err != nil {
			return err
		}
		err = unpack(root, file.Name, file.FileInfo(), from)
		from.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// unpack writes one file or folder. A release has nothing else, such as links.
func unpack(root *os.Root, name string, info fs.FileInfo, from io.Reader) error {
	name = path.Clean(name)
	if info.IsDir() {
		return root.MkdirAll(filepath.FromSlash(name), 0o755)
	}
	if !info.Mode().IsRegular() {
		return Problemf("The download has something unexpected: %s", name)
	}
	if err := root.MkdirAll(filepath.FromSlash(path.Dir(name)), 0o755); err != nil {
		return err
	}
	to, err := root.OpenFile(filepath.FromSlash(name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644|info.Mode().Perm()&0o111)
	if err != nil {
		return err
	}
	_, err = io.Copy(to, from)
	return errors.Join(err, to.Close())
}

// UpdateFolder is where an update is unpacked. Each one replaces the last.
func UpdateFolder() (string, error) { return statePath("update") }

// newer compares two versions such as v1.2.3. Anything else is never newer.
func newer(version, than string) bool {
	a, ok := parseVersion(version)
	b, _ := parseVersion(than)
	if !ok || than == "" {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func parseVersion(text string) (parts [3]int, ok bool) {
	n, _ := fmt.Sscanf(text, "v%d.%d.%d", &parts[0], &parts[1], &parts[2])
	return parts, n == 3 && text == fmt.Sprintf("v%d.%d.%d", parts[0], parts[1], parts[2])
}
