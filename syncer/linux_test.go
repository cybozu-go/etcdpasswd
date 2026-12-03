package syncer

import (
	"errors"
	"os/exec"
	"os/user"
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

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		out, err := runCommand("sh", "-c", "printf hello; printf ignored >&2")
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != "hello" {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("exit with error", func(t *testing.T) {
		t.Parallel()

		_, err := runCommand("sh", "-c", "printf stdout; printf ' something wrong \n' >&2; exit 3", "arg with space")
		if err == nil {
			t.Fatal("error is expected")
		}

		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("the error does not wrap *exec.ExitError: %v", err)
		}
		if ee.ExitCode() != 3 {
			t.Errorf("unexpected exit code: %d", ee.ExitCode())
		}

		want := `command sh ["-c" "printf stdout; printf ' something wrong \n' >&2; exit 3" "arg with space"] failed: exit status 3: stderr: something wrong`
		if err.Error() != want {
			t.Errorf("unexpected error message:\ngot:  %s\nwant: %s", err, want)
		}
	})
}
