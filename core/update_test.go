package core

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// serve publishes a release v1.10.0 with one download.
func serve(t *testing.T, name string, data []byte, digest string) {
	version := Version
	Version = "v1.9.2"
	server := httptest.NewServer(nil)
	t.Cleanup(func() { server.Close(); Version = version })
	if digest == "" {
		sum := sha256.Sum256(data)
		digest = hex.EncodeToString(sum[:])
	}
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			fmt.Fprintf(w, `{"tag_name": "v1.10.0", "assets": [{"name": "%s", "digest": "sha256:%s", "browser_download_url": "%s/file"}]}`, name, digest, server.URL)
		case "/file":
			_, _ = w.Write(data)
		default:
			http.NotFound(w, r)
		}
	})
	t.Setenv("SHARD_RELEASE_URL", server.URL+"/latest")
}

func tarball(t *testing.T, files ...tar.Header) []byte {
	var out bytes.Buffer
	packed := gzip.NewWriter(&out)
	writer := tar.NewWriter(packed)
	for _, file := range files {
		if file.Typeflag == tar.TypeReg {
			file.Size = 2
		}
		if err := writer.WriteHeader(&file); err != nil {
			t.Fatal(err)
		}
		if file.Typeflag == tar.TypeReg {
			fmt.Fprint(writer, "hi")
		}
	}
	writer.Close()
	packed.Close()
	return out.Bytes()
}

func TestVersions(t *testing.T) {
	for _, one := range []struct {
		version, than string
		newer         bool
	}{{"v1.10.0", "v1.9.9", true}, {"v2.0.0", "v1.9.9", true}, {"v1.2.3", "v1.2.3", false}, {"v1.2.2", "v1.2.3", false},
		{"", "v1.0.0", false}, {"v9", "v1.0.0", false}, {"v2.0.0-rc1", "v1.0.0", false}, {"v2.0.0", "", false}} {
		equal(t, newer(one.version, one.than), one.newer)
	}
}

func TestReleaseURL(t *testing.T) {
	t.Setenv("SHARD_RELEASE_URL", "")
	equal(t, releaseURL(), "https://api.github.com/repos/ayydany/shard/releases/latest")
}

func TestUpdateIsSeenOnce(t *testing.T) {
	f := setUp(t)
	now := time.Unix(1_800_000_000, 0)
	equal(t, TakeUpdateCheck(now), false) // A checkout never looks.
	serve(t, "x", nil, "")
	equal(t, TakeUpdateCheck(now), true)
	equal(t, TakeUpdateCheck(now.Add(time.Minute)), false)
	equal(t, TakeUpdateCheck(now.Add(UpdateEvery)), true)
	equal(t, AvailableUpdate(), "")
	release, err := LatestRelease()
	f.ok(err)
	equal(t, release.Newer(), true)
	equal(t, AvailableUpdate(), "v1.10.0")
	equal(t, TakeUpdateCheck(now.Add(UpdateEvery+time.Minute)), false)
	Version = "v1.10.0" // Installed.
	equal(t, AvailableUpdate(), "")
}

func TestDownload(t *testing.T) {
	f := setUp(t)
	folder := filepath.Join(f.root, "update")
	f.write(filepath.Join(folder, "old"), "old")
	serve(t, "a.tar.gz", tarball(t, tar.Header{Name: "shard/", Typeflag: tar.TypeDir, Mode: 0o755},
		tar.Header{Name: "shard/sub/run.sh", Typeflag: tar.TypeReg, Mode: 0o755}), "")
	release, err := LatestRelease()
	f.ok(err)
	f.ok(release.Download("a.tar.gz", folder))
	info, err := os.Stat(filepath.Join(folder, "shard/sub/run.sh"))
	f.ok(err)
	equal(t, info.Size(), 2)
	equal(t, filepath.Separator == '\\' || info.Mode().Perm()&0o100 != 0, true)
	if _, err := os.Stat(filepath.Join(folder, "old")); err == nil {
		t.Fatal("the last update is still there")
	}
	if err := release.Download("b.zip", folder); err == nil {
		t.Fatal("there is no b.zip")
	}
}

func TestDownloadZip(t *testing.T) {
	f := setUp(t)
	var data bytes.Buffer
	writer := zip.NewWriter(&data)
	file, err := writer.Create("install.ps1")
	f.ok(err)
	fmt.Fprint(file, "hi")
	f.ok(writer.Close())
	serve(t, "a.zip", data.Bytes(), "")
	release, err := LatestRelease()
	f.ok(err)
	f.ok(release.Download("a.zip", filepath.Join(f.root, "update")))
	got, err := os.ReadFile(filepath.Join(f.root, "update/install.ps1"))
	f.ok(err)
	equal(t, string(got), "hi")
}

func TestBadDownloads(t *testing.T) {
	for name, one := range map[string]struct {
		data   []byte
		digest string
	}{
		"damaged": {tarball(t, tar.Header{Name: "a", Typeflag: tar.TypeReg}), strings.Repeat("0", 64)},
		"outside": {tarball(t, tar.Header{Name: "../a", Typeflag: tar.TypeReg}), ""},
		"link":    {tarball(t, tar.Header{Name: "a", Linkname: "/etc", Typeflag: tar.TypeSymlink}), ""},
	} {
		t.Run(name, func(t *testing.T) {
			f := setUp(t)
			serve(t, "a.tar.gz", one.data, one.digest)
			release, err := LatestRelease()
			f.ok(err)
			if err := release.Download("a.tar.gz", filepath.Join(f.root, "update")); err == nil {
				t.Fatal("it was accepted")
			}
			if _, err := os.Stat(filepath.Join(f.root, "a")); err == nil {
				t.Fatal("it got out")
			}
		})
	}
}
