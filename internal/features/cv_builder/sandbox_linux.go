package cvbuilder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func runCompilerOS(ctx context.Context, engine string, jobDir string, srcName string) (string, error) {
	args, err := compilerArgs(engine, jobDir, srcName)
	if err != nil {
		return "", err
	}

	resolvedBin, err := exec.LookPath(args[0])
	if err != nil {
		return "", fmt.Errorf("compilador no encontrado: %w", err)
	}
	args[0] = resolvedBin

	env := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=" + jobDir,
		"TMPDIR=" + jobDir,
		"LANG=C.UTF-8",
		"HTTP_PROXY=http://127.0.0.1:1",
		"HTTPS_PROXY=http://127.0.0.1:1",
		"NO_PROXY=",
		"openin_any=p",
		"openout_any=p",
		"shell_escape=f",
	}

	bwrap, bwrapErr := exec.LookPath("bwrap")
	requireSandbox := strings.EqualFold(strings.TrimSpace(os.Getenv("GO_ENV")), "prod") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("CV_REQUIRE_SANDBOX")), "true")
	if bwrapErr != nil && requireSandbox {
		return "", errors.New("sandbox de compilación (bwrap) no disponible en el servidor")
	}

	if bwrapErr == nil {
		bw := []string{
			bwrap,
			"--dev", "/dev",
			"--proc", "/proc",
			"--tmpfs", "/tmp",
		}

		roPaths := []string{
			"/usr",
			"/bin",
			"/sbin",
			"/lib",
			"/lib64",
			"/etc/fonts",
			"/etc/ld.so.cache",
			"/etc/ld.so.conf",
			"/etc/ld.so.conf.d",
		}
		binDir := filepath.Dir(resolvedBin)
		if !strings.HasPrefix(binDir, "/usr") && binDir != "/bin" && binDir != "/sbin" {
			roPaths = append(roPaths, binDir)
		}

		for _, p := range roPaths {
			if _, statErr := os.Stat(p); statErr == nil {
				bw = append(bw, "--ro-bind", p, p)
			}
		}

		if engine == EngineTypst {
			if pk := typstPackageCache(); pk != "" {
				if _, statErr := os.Stat(pk); statErr == nil {
					bw = append(bw, "--ro-bind", pk, pk)
					env = append(env, "TYPST_PACKAGE_CACHE_PATH="+pk)
				}
			}
			if h, homeErr := os.UserHomeDir(); homeErr == nil {
				fonts := filepath.Join(h, ".local", "share", "fonts")
				if _, statErr := os.Stat(fonts); statErr == nil {
					bw = append(bw, "--ro-bind", fonts, fonts)
					env = append(env, "TYPST_FONT_PATHS="+fonts)
				}
			}
		}

		if prlimit, prErr := exec.LookPath("prlimit"); prErr == nil {
			args = append([]string{prlimit, "--as=1073741824"}, args...)
		}

		args = append(append(bw, []string{
			"--bind", jobDir, jobDir,
			"--unshare-all",
			"--die-with-parent",
			"--new-session",
			"--chdir", jobDir,
		}...), args...)
	} else if prlimit, prErr := exec.LookPath("prlimit"); prErr == nil {
		args = append([]string{prlimit, "--as=1073741824"}, args...)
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
