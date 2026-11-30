package main

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/majd/ipatool/v2/pkg/appstore"
	"github.com/majd/ipatool/v2/pkg/util/operatingsystem"
	"howett.net/plist"
)

type packageFixture struct {
	output       appstore.DownloadOutput
	downloadErr  error
	licenseErr   error
	licenseCalls int
}

func (f *packageFixture) Download(appstore.DownloadInput) (appstore.DownloadOutput, error) {
	return f.output, f.downloadErr
}

func (f *packageFixture) ReplicateSinf(input appstore.ReplicateSinfInput) error {
	f.licenseCalls++
	if f.licenseErr != nil {
		return f.licenseErr
	}
	store := appstore.NewAppStore(appstore.Args{OperatingSystem: operatingsystem.New()})
	return store.ReplicateSinf(input)
}

func TestDownloadWritesEveryManifestLicense(t *testing.T) {
	paths := []string{"SC_Info/App.sinf", "PlugIns/Widget.appex/SC_Info/Widget.sinf"}
	packagePath := filepath.Join(t.TempDir(), "App.ipa")
	file, err := os.Create(packagePath)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(file)
	for name, value := range map[string]any{
		"Payload/App.app/Info.plist":             map[string]any{"CFBundleExecutable": "App"},
		"Payload/App.app/SC_Info/Manifest.plist": map[string]any{"SinfPaths": paths},
	} {
		data, err := plist.Marshal(value, plist.XMLFormat)
		if err != nil {
			t.Fatal(err)
		}
		entry, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	fixture := &packageFixture{output: appstore.DownloadOutput{
		DestinationPath: packagePath,
		Sinfs:           []appstore.Sinf{{ID: 0, Data: []byte("test-only-app-license")}, {ID: 1, Data: []byte("test-only-widget-license")}},
	}}
	if err := downloadWithLicense(fixture, appstore.DownloadInput{Platform: appstore.PlatformIPhone}); err != nil {
		t.Fatal(err)
	}
	archive, err := zip.OpenReader(packagePath)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	for i, path := range paths {
		entry, err := archive.Open("Payload/App.app/" + path)
		if err != nil {
			t.Fatalf("download returned success without required license %s: %v", path, err)
		}
		data, err := io.ReadAll(entry)
		_ = entry.Close()
		if err != nil || string(data) != string(fixture.output.Sinfs[i].Data) {
			t.Fatalf("wrong authorization content at %s", path)
		}
	}
}

func TestLicenseFailureFailsTheDownload(t *testing.T) {
	failure := errors.New("authorization write failed")
	fixture := &packageFixture{licenseErr: failure}
	if err := downloadWithLicense(fixture, appstore.DownloadInput{Platform: appstore.PlatformIPhone}); !errors.Is(err, failure) {
		t.Fatalf("license failure was ignored: %v", err)
	}
}

func TestFailedTransferDoesNotWriteAuthorization(t *testing.T) {
	failure := errors.New("transfer interrupted")
	fixture := &packageFixture{downloadErr: failure}
	if err := downloadWithLicense(fixture, appstore.DownloadInput{Platform: appstore.PlatformIPhone}); !errors.Is(err, failure) || fixture.licenseCalls != 0 {
		t.Fatalf("authorization ran after a failed transfer: %v", err)
	}
}

func TestMacPackageWithoutMobileLicense(t *testing.T) {
	fixture := &packageFixture{}
	if err := downloadWithLicense(fixture, appstore.DownloadInput{Platform: appstore.PlatformMacOS}); err != nil || fixture.licenseCalls != 0 {
		t.Fatalf("native Mac package was passed through mobile authorization: %v", err)
	}
}
