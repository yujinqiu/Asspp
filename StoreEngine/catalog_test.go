package main

import (
	"os"
	"testing"

	"github.com/majd/ipatool/v2/pkg/appstore"
	"github.com/majd/ipatool/v2/pkg/util/machine"
	"github.com/majd/ipatool/v2/pkg/util/operatingsystem"
)

// Live catalog verification uses public metadata only, without Keychain access.
func TestLiveMuzeStorefrontLookup(t *testing.T) {
	if os.Getenv("ASSPP_LIVE_STORE_TEST") != "1" {
		t.Skip("set ASSPP_LIVE_STORE_TEST=1 to verify Apple's live storefront")
	}
	jar, err := newSessionJar(nil)
	if err != nil {
		t.Fatal(err)
	}
	system := operatingsystem.New()
	store := appstore.NewAppStore(appstore.Args{CookieJar: jar, OperatingSystem: system, Machine: machine.New(machine.Args{OS: system})})
	result, err := store.Lookup(appstore.LookupInput{
		Account: appstore.Account{StoreFront: "143441-1,29"}, AppID: 6817264761, Platform: appstore.PlatformIPhone,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.App.ID != 6817264761 || result.App.BundleID != "bot.muze.app" {
		t.Fatalf("unexpected catalog app: %d %s", result.App.ID, result.App.BundleID)
	}
}
