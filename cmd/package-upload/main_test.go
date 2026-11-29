package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	publicmanifest "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"
	"google.golang.org/protobuf/proto"
)

func TestManifestPathKeepsFullVersionedName(t *testing.T) {
	got := manifestPath("dist/app-links-0.1.2-linux-amd64")
	want := "dist/app-links-0.1.2-linux-amd64.manifest.json"
	if got != want {
		t.Fatalf("manifestPath() = %q, want %q", got, want)
	}
}

// Exercise the release CLI and the archive the host installs. Its manifest must
// match the binary's declarations, including presentation and every platform.
func TestUploadManifestMatchesRuntimeDeclarations(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	template, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	expected, err := publicmanifest.Load(template)
	if err != nil {
		t.Fatal(err)
	}
	binary := []byte("package contract fixture")
	path := filepath.Join(t.TempDir(), "app-links-test")
	if err := os.WriteFile(path, binary, 0o755); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "run", "./cmd/package-upload", "--binary", path, "--version", "0.7.2", "--goos", "linux", "--goarch", "amd64", "--plugin-id", expected.GetPluginId())
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("packager failed: %v %s", err, output)
	}
	pack, err := zip.OpenReader(path + ".silo-plugin.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer pack.Close()
	entry, err := pack.Open("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	defer entry.Close()
	data, err := io.ReadAll(entry)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := publicmanifest.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(binary)
	expected.Version = "0.7.2"
	expected.Checksum = hex.EncodeToString(sum[:])
	if !proto.Equal(expected, actual) {
		t.Fatal("upload package changed the runtime manifest declarations")
	}
	plugin, err := pack.Open("plugin")
	if err != nil {
		t.Fatal(err)
	}
	defer plugin.Close()
	payload, err := io.ReadAll(plugin)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != string(binary) {
		t.Fatal("upload package changed the plugin binary")
	}
}
