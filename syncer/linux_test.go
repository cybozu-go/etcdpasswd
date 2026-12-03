package syncer

import (
	"os/user"
	"strings"
	"testing"
)

func TestMakeUser(t *testing.T) {
	t.Parallel()

	uu, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}

	u, err := makeUser(uu)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%#v", u)
}

func TestRunCommand(t *testing.T) {
	t.Parallel()

	_, err := runCommand("sh", "-c", "printf 'test-%s' stderr >&2; exit 1")
	if err == nil || !strings.Contains(err.Error(), "test-stderr") {
		t.Fatalf("unexpected error: %v", err)
	}
}
