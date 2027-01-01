package core

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func isRoot() bool {
	return os.Geteuid() == 0
}

func requireRoot(apply bool) bool {
	if apply && !isRoot() {
		fmt.Fprintln(os.Stderr, "[错误] 该操作需要 root 权限，请使用 sudo 运行。")
		return false
	}
	return true
}

func runCmd(name string, args ...string) (int, string, string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode(), string(out), string(exitErr.Stderr)
		}
		return 1, "", err.Error()
	}
	return 0, string(out), ""
}

func runCmdTimeout(timeout time.Duration, name string, args ...string) (int, string, string) {
	ctx, cancel := contextWithTimeout(timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return 124, "", "命令执行超时"
		}
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode(), string(out), string(exitErr.Stderr)
		}
		return 1, "", err.Error()
	}
	return 0, string(out), ""
}

func printSection(title string) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf(" %s\n", title)
	fmt.Println(strings.Repeat("=", 60))
}

func printKV(key, value string, indent int) {
	prefix := strings.Repeat("  ", indent)
	fmt.Printf("%s%-20s %s\n", prefix, key, value)
}

func confirm(prompt string) bool {
	fmt.Printf("%s [y/N]: ", prompt)
	var answer string
	_, _ = fmt.Scanln(&answer)
	return strings.ToLower(strings.TrimSpace(answer)) == "y"
}
