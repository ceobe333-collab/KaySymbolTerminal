//go:build !windows

package main

import "os/exec"

func quietEncoder(_ *exec.Cmd) {}
