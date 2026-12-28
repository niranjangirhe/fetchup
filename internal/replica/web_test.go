package replica_test

import (
	"context"
	"net/http/httptest"
	"os"
	process "os/exec"
	"strings"
	"testing"

	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/server"
	"github.com/niranjangirhe/fetchup/internal/store"
)

// throughWeb makes the devices in these tests reach the list through
// Fetchup's web version on a host, not in its database.
var throughWeb = os.Getenv("FETCHUP_TEST_WEB") != ""

const webKey = "0123456789abcdefghijklmnopqrstuvwxyz"

// startWeb is `todo online` for the list at address.
func startWeb(t *testing.T, address string) (url string) {
	t.Helper()
	db, err := store.Open(context.Background(), address)
	if err != nil {
		t.Fatal(err)
	}
	svc := core.New(db)
	stop := svc.Sync(discard)
	h, err := server.Handler(svc, server.Options{Token: webKey, Version: "test", UserName: "me", Online: true})
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(h)
	t.Cleanup(func() {
		s.CloseClientConnections()
		s.Close()
		stop()
		db.Close()
	})
	return s.URL
}

// The copy of a list on a web server keeps all the promises that the one of
// a list in a database does: the same tests, run once more.
func TestOfAWebServer(t *testing.T) {
	if throughWeb {
		t.Skip("this is that run")
	}
	skip := strings.Join([]string{
		"TestCopiesAreSeparate",          // about addresses of databases
		"TestQueueInADamagedCopy",        // opens the database itself
		"TestSaveDuringTheFirstDownload", // server.Relay answers until the copy is complete
	}, "|")
	const long = "TestDevicesMeet|TestCopyStaysTheSame|TestManyWaiting|TestRestoreTwice"
	for name, args := range map[string][]string{
		"long": {"-test.run", long}, "the others": {"-test.skip", skip + "|" + long},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cmd := process.Command(os.Args[0], args...)
			cmd.Env = append(os.Environ(), "FETCHUP_TEST_WEB=1")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}
