package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
)

// bridgeCommand is what a stdio client runs, "" when unknown.
func bridgeCommand() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	return exe
}

// runBridge serves a stdio MCP client when the app is started with
// mcp.BridgeFlag, and reports whether it was.
func runBridge(args []string) bool {
	if len(args) == 0 || args[0] != mcp.BridgeFlag {
		return false
	}
	b := mcp.ParseBridge(args[1:], os.Getenv)
	if !mcp.NoLaunch(args[1:]) {
		b.Launch = launchApp
	}
	_ = b.Run(context.Background(), os.Stdin, os.Stdout)
	return true
}

// launchApp starts the app in the background, without the bridge's pipes.
func launchApp() error {
	exe := bridgeCommand()
	if exe == "" {
		return os.ErrNotExist
	}
	var cmd *exec.Cmd
	if i := strings.Index(exe, ".app/Contents/MacOS/"); runtime.GOOS == "darwin" && i >= 0 {
		// open -g keeps the window from taking the focus from the client.
		cmd = exec.Command("open", "-g", "-a", exe[:i+len(".app")])
	} else {
		cmd = exec.Command(exe)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
