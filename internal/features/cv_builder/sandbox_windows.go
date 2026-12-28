package cvbuilder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func runCompilerOS(ctx context.Context, engine string, jobDir string, srcName string) (string, error) {
	args, err := compilerArgs(engine, jobDir, srcName)
	if err != nil {
		return "", err
	}

	env := append(os.Environ(),
		"openin_any=p",
		"openout_any=p",
		"shell_escape=f",
	)

	if engine == EngineTypst {
		if pk := typstPackageCache(); pk != "" {
			env = append(env, "TYPST_PACKAGE_CACHE_PATH="+pk)
		}
	}

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = jobDir
	cmd.Env = env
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
