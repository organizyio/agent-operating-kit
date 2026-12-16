//go:build aix || darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package github

import (
	"context"
	"os/exec"
	"syscall"
)

func processGroupSupported() bool { return true }
func configureProcessGroup(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return nil
}
func killProcessGroup(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
func runBoundedProcess(ctx context.Context, cmd *exec.Cmd, limit int) ([]byte, bool, error) {
	// Let os/exec own the copy so Wait drains stdout before closing the pipe.
	// The caller sets WaitDelay to bound pipes held open by descendants.
	output := limitedBuffer{limit: limit}
	cmd.Stdout = &output
	if err := cmd.Start(); err != nil {
		return nil, false, err
	}
	finished := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			killProcessGroup(cmd)
		case <-finished:
		}
	}()
	waitErr := cmd.Wait()
	close(finished)
	killProcessGroup(cmd)
	return append([]byte(nil), output.Bytes()...), output.err != nil, waitErr
}
