package main

import (
	_ "embed"

	publicmanifest "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"
	sdkruntime "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"
	pluginimpl "github.com/attmonk/attmonk-plugin-app-links/internal/plugin"
	"github.com/attmonk/attmonk-plugin-app-links/internal/store"
)

//go:embed manifest.json
var manifestJSON []byte
var buildVersion string

func main() {
	manifest, err := publicmanifest.Load(manifestJSON)
	if err != nil {
		panic(err)
	}
	if err := publicmanifest.ValidateCatalogPresentation(manifest, "https://github.com/attmonk/attmonk-plugin-app-links"); err != nil {
		panic(err)
	}
	sdkruntime.ServeManifest(manifestJSON, buildVersion, sdkruntime.CapabilityServers{
		HttpRoutes: pluginimpl.NewHTTPRoutesServer(store.New("")),
	})
}
