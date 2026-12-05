package dockerapp

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestAgentDeployStartsProxyInInheritedProcessGroup(t *testing.T) {
	dir := t.TempDir()
	proxy := filepath.Join(dir, "docker")
	if err := os.WriteFile(proxy, []byte("#!/bin/sh\nprintf '%s\\n' \"$PWD\" \"$*\"\nps -o pgid= -p $$ | tr -d ' '\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("NRE_PLUGIN_DOCKER_PROXY_ENDPOINT", "unix:/run/nre-plugin/docker-proxy.sock")
	var output bytes.Buffer
	wait, _, err := defaultDeployStarter(dir, &output, "compose", "up", "-d")
	if err != nil {
		t.Fatal(err)
	}
	if err := wait(); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("%s\ncompose up -d\n%d\n", dir, syscall.Getpgrp())
	if output.String() != want {
		t.Fatalf("proxy invocation = %q, want %q", output.String(), want)
	}
}
