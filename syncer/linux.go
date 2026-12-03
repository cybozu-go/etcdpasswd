package syncer

import (
	"errors"
	"fmt"
	"os/exec"
	"os/user"
	"strconv"
	"strings"

	"github.com/cybozu-go/etcdpasswd"
)

// runCommand runs a command without a context so cancellation cannot interrupt
// changes to users or groups. Errors include the command, arguments, and stderr.
func runCommand(name string, args ...string) ([]byte, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			return nil, fmt.Errorf("command %s %q failed: %w: stderr: %s", name, args, err, strings.TrimSpace(string(ee.Stderr)))
		}
		return nil, fmt.Errorf("command %s %q failed: %w", name, args, err)
	}
	return out, nil
}

func gid2Name(gid string) string {
	g, err := user.LookupGroupId(gid)
	if err != nil {
		return gid
	}
	return g.Name
}

func makeUser(uu *user.User) (*etcdpasswd.User, error) {
	u := &etcdpasswd.User{
		Name:        uu.Username,
		DisplayName: uu.Name,
	}

	uid, err := strconv.Atoi(uu.Uid)
	if err != nil {
		return nil, err
	}
	u.UID = uid
	u.Group = gid2Name(uu.Gid)

	gids, err := uu.GroupIds()
	if err != nil {
		return nil, err
	}
	gnames := make([]string, 0, len(gids))
	for _, gid := range gids {
		if gid == uu.Gid {
			continue
		}
		gnames = append(gnames, gid2Name(gid))
	}
	u.Groups = gnames

	out, err := runCommand("getent", "passwd", uu.Username)
	if err != nil {
		return nil, err
	}
	fields := strings.Split(strings.TrimSpace(string(out)), ":")
	u.Shell = fields[len(fields)-1]

	pubkeys, err := getPubKeys(uu.HomeDir)
	if err != nil {
		return nil, err
	}
	u.PubKeys = pubkeys

	return u, nil
}
