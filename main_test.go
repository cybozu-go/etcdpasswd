package etcdpasswd

import (
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/cybozu-go/etcdutil"
)

const (
	etcdClientURL = "http://localhost:12379"
	etcdPeerURL   = "http://localhost:12380"
)

func testMain(m *testing.M) int {
	ci := os.Getenv("CI") == "true"
	if ci {
		return m.Run()
	}

	etcdPath, err := os.MkdirTemp("", "etcdpasswd-test")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	cmd := exec.Command("etcd",
		"--data-dir", etcdPath,
		"--initial-cluster", "default="+etcdPeerURL,
		"--listen-peer-urls", etcdPeerURL,
		"--initial-advertise-peer-urls", etcdPeerURL,
		"--listen-client-urls", etcdClientURL,
		"--advertise-client-urls", etcdClientURL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Start()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.RemoveAll(etcdPath)
		return 1
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		os.RemoveAll(etcdPath)
	}()

	return m.Run()
}

func TestMain(m *testing.M) {
	os.Exit(testMain(m))
}

func newTestClient(t *testing.T) Client {
	var clientURL string
	ci := os.Getenv("CI") == "true"
	if ci {
		clientURL = "http://localhost:2379"
	} else {
		clientURL = etcdClientURL
	}

	cfg := etcdutil.NewConfig(t.Name() + "/")
	cfg.Endpoints = []string{clientURL}

	etcd, err := etcdutil.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return Client{etcd}
}
