//go:build !android

package engine

import (
	"fmt"
	"os"
	"runtime"

	vivaupdate "github.com/vivaui/viva/update"
)

// runInstaller dispatches verified artifact installation via github.com/vivaui/viva/update.
// Replaced in unit tests to verify the end-to-end download & checksum flow safely.
var runInstaller = func(v UpdateView, artifactPath string, onStep func(string), quit func()) error {
	var opts vivaupdate.InstallOptions
	opts.Version = v.Version
	opts.Progress = onStep

	switch v.Kind {
	case "nsis":
		opts.Artifact = artifactPath
		opts.Asset = vivaupdate.Asset{OS: "windows", Arch: runtime.GOARCH, Format: vivaupdate.FormatNSIS}
		opts.App = "VivaZipline"

	case "zip-exe":
		staging, err := stageWindowsPortableZip(artifactPath)
		if err != nil {
			return err
		}
		defer os.RemoveAll(staging)
		opts.Payload = staging
		opts.Asset = vivaupdate.Asset{OS: "windows", Arch: runtime.GOARCH, Format: vivaupdate.FormatZIP}

	case "macos-zip":
		opts.Artifact = artifactPath
		opts.Asset = vivaupdate.Asset{OS: "darwin", Arch: runtime.GOARCH, Format: vivaupdate.FormatZIP}
		opts.App = "dev.vivazipline.app"

	case "tar.gz":
		opts.Artifact = artifactPath
		opts.Asset = vivaupdate.Asset{OS: "linux", Arch: runtime.GOARCH, Format: vivaupdate.FormatTarGz}
		opts.App = "VivaZipline"

	default:
		return fmt.Errorf("unsupported update package kind %q", v.Kind)
	}

	return vivaupdate.Install(opts, quit)
}
