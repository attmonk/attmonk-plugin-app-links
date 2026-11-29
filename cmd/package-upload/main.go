package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	publicmanifest "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	binaryPath := flag.String("binary", "", "binary path")
	version := flag.String("version", "", "plugin version")
	goos := flag.String("goos", "", "target os")
	goarch := flag.String("goarch", "", "target arch")
	pluginID := flag.String("plugin-id", "", "plugin id")
	flag.Parse()

	if *binaryPath == "" || *version == "" || *goos == "" || *goarch == "" || *pluginID == "" {
		panic("binary, version, goos, goarch, and plugin-id are required")
	}
	data, err := os.ReadFile(*binaryPath)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(data)
	checksum := hex.EncodeToString(sum[:])

	manifestData, err := os.ReadFile("manifest.json")
	if err != nil {
		panic(err)
	}
	manifest, err := publicmanifest.Load(manifestData)
	if err != nil {
		panic(err)
	}
	if err := publicmanifest.ValidateCatalogPresentation(manifest, "https://github.com/attmonk/attmonk-plugin-app-links"); err != nil {
		panic(err)
	}
	if manifest.GetPluginId() != *pluginID {
		panic("plugin id does not match the runtime manifest")
	}
	declared := false
	for _, target := range manifest.GetSupportedPlatforms() {
		if target.GetOs() == *goos && target.GetArch() == *goarch {
			declared = true
		}
	}
	if !declared {
		panic("build target is not declared by the runtime manifest")
	}
	// The target selects a binary, not a subset of the runtime declarations.
	manifest.Version = *version
	manifest.Checksum = checksum
	if err := publicmanifest.Validate(manifest); err != nil {
		panic(err)
	}

	outManifest := manifestPath(*binaryPath)
	encodedManifest, err := protojson.MarshalOptions{UseProtoNames: true, Indent: "  "}.Marshal(manifest)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(outManifest, append(encodedManifest, '\n'), 0o644); err != nil {
		panic(err)
	}
	if err := os.WriteFile(*binaryPath+".sha256", []byte(fmt.Sprintf("%s  %s\n", checksum, filepath.Base(*binaryPath))), 0o644); err != nil {
		panic(err)
	}
	zipPath := *binaryPath + ".silo-plugin.zip"
	if err := writeZip(zipPath, *binaryPath, outManifest); err != nil {
		panic(err)
	}
}

func manifestPath(binaryPath string) string {
	// Binary names carry no extension; filepath.Ext would treat ".2-linux-amd64" as one.
	return binaryPath + ".manifest.json"
}

func writeZip(zipPath, binaryPath, manifestPath string) error {
	out, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer out.Close()
	writer := zip.NewWriter(out)
	if err := addFile(writer, binaryPath, "plugin"); err != nil {
		_ = writer.Close()
		return err
	}
	if err := addFile(writer, manifestPath, "manifest.json"); err != nil {
		_ = writer.Close()
		return err
	}
	return writer.Close()
}

func addFile(writer *zip.Writer, path, name string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = name
	if info.Mode()&0o111 != 0 {
		header.SetMode(0o755)
	}
	fileWriter, err := writer.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(fileWriter, in)
	return err
}
