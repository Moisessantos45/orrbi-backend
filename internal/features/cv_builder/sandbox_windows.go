package cvbuilder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func buildCleanWindowsEnv(engine string, jobDir string, binPath string) []string {
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		systemRoot = `C:\Windows`
	}
	winDir := os.Getenv("WINDIR")
	if winDir == "" {
		winDir = systemRoot
	}

	pathParts := []string{
		filepath.Join(systemRoot, "System32"),
		systemRoot,
	}
	if binDir := filepath.Dir(binPath); binDir != "" && binDir != "." {
		pathParts = append(pathParts, binDir)
	}

	env := []string{
		"SystemRoot=" + systemRoot,
		"WINDIR=" + winDir,
		"PATH=" + strings.Join(pathParts, ";"),
		"TEMP=" + jobDir,
		"TMP=" + jobDir,
		"USERPROFILE=" + jobDir,
		"HTTP_PROXY=http://127.0.0.1:1",
		"HTTPS_PROXY=http://127.0.0.1:1",
		"NO_PROXY=",
		"openin_any=p",
		"openout_any=p",
		"shell_escape=f",
	}

	if engine == EngineTypst {
		if pk := typstPackageCache(); pk != "" {
			env = append(env, "TYPST_PACKAGE_CACHE_PATH="+pk)
		}
	}

	return env
}

func createSandboxJobObject() (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}

	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE |
				windows.JOB_OBJECT_LIMIT_PROCESS_MEMORY |
				windows.JOB_OBJECT_LIMIT_JOB_MEMORY |
				windows.JOB_OBJECT_LIMIT_ACTIVE_PROCESS,
			ActiveProcessLimit: 8,
		},
		ProcessMemoryLimit: sandboxMemoryBytes,
		JobMemoryLimit:     sandboxMemoryBytes,
	}

	_, err = windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		_ = windows.CloseHandle(job)
		return 0, err
	}

	return job, nil
}

func assignProcessToJob(job windows.Handle, pid int) error {
	proc, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return err
	}
	defer func() {
		_ = windows.CloseHandle(proc)
	}()
	return windows.AssignProcessToJobObject(job, proc)
}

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

	job, err := createSandboxJobObject()
	if err != nil {
		return "", fmt.Errorf("no se pudo crear el sandbox de compilación: %w", err)
	}
	defer func() {
		_ = windows.CloseHandle(job)
	}()

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = jobDir
	cmd.Env = buildCleanWindowsEnv(engine, jobDir, resolvedBin)
	cmd.WaitDelay = 2 * time.Second

	var out limitedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Start(); err != nil {
		return out.buf.String(), err
	}

	if err := assignProcessToJob(job, cmd.Process.Pid); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return out.buf.String(), fmt.Errorf("no se pudo aislar el proceso de compilación: %w", err)
	}

	err = cmd.Wait()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = fmt.Errorf("tiempo de compilación excedido (%s)", CompileTimeout)
	}
	return out.buf.String(), err
}
