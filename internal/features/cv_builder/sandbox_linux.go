package cvbuilder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

func runCompilerOS(ctx context.Context, engine string, jobDir string, srcName string) (string, error) {
	args, err := compilerArgs(engine, jobDir, srcName)
	if err != nil {
		return "", err
	}

	env := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=" + jobDir,
		"LANG=C.UTF-8",
		"openin_any=p",
		"openout_any=p",
		"shell_escape=f",
	}

	if bwrap, err := exec.LookPath("bwrap"); err == nil {
		bw := []string{
			bwrap,
			"--ro-bind", "/", "/",
			"--dev", "/dev",
			"--proc", "/proc",
			"--tmpfs", "/tmp",
			"--tmpfs", "/home",
			"--tmpfs", "/root",
		}
		if engine == EngineTypst {
			if pk := typstPackageCache(); pk != "" {
				if _, err := os.Stat(pk); err == nil {
					bw = append(bw, "--ro-bind", pk, pk)
					env = append(env, "TYPST_PACKAGE_CACHE_PATH="+pk)
				}
			}
			if h, err := os.UserHomeDir(); err == nil {
				fonts := filepath.Join(h, ".local", "share", "fonts")
				if _, err := os.Stat(fonts); err == nil {
					bw = append(bw, "--ro-bind", fonts, fonts)
					env = append(env, "TYPST_FONT_PATHS="+fonts)
				}
			}
		}
		args = append(append(bw, []string{
			"--bind", jobDir, jobDir,
			"--unshare-all",
			"--die-with-parent",
			"--new-session",
			"--chdir", jobDir,
		}...), args...)
	}

	if niceBin, err := exec.LookPath("nice"); err == nil {
		args = append([]string{niceBin, "-n", "15"}, args...)
	}

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = jobDir
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
	cmd.WaitDelay = 2 * time.Second

	var out limitedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err = cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = fmt.Errorf("tiempo de compilación excedido (%s)", CompileTimeout)
	}
	return out.buf.String(), err
}
