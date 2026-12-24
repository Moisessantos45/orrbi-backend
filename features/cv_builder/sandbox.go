package cvbuilder

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	MaxSourceBytes = 1 << 20
	CompileTimeout = 30 * time.Second
	maxLogBytes    = 256 << 10
)

type validationRule struct {
	re  *regexp.Regexp
	msg string
}

func makeRule(pattern string, msg string) validationRule {
	return validationRule{re: regexp.MustCompile(pattern), msg: msg}
}

var latexRules = []validationRule{
	makeRule(`\\write\s*18`, "shell escape no permitido"),
	makeRule(`\\immediate\s*\\write`, "escritura directa no permitida"),
	makeRule(`\\openout`, "openout no permitido"),
	makeRule(`\\openin`, "openin no permitido"),
	makeRule(`\\read\b`, "read no permitido"),
	makeRule(`\\(directlua|latelua|luaexec)`, "código Lua no permitido"),
	makeRule(`\\begin\s*\{\s*luacode\*?\s*\}`, "luacode no permitido"),
	makeRule(`\{\s*(shellesc|minted|pythontex|sagetex|gnuplottex|write18)\s*\}`, "paquete prohibido"),
	makeRule(`\\(input|include|includeonly|usepackage|RequirePackage|documentclass|lstinputlisting|verbatiminput|includegraphics|includepdf)\s*(\[[^\]]*\])?\s*\{\s*[|/~]`, "ruta absoluta o pipe no permitido"),
	makeRule(`\\(input|include|lstinputlisting|verbatiminput|includegraphics|includepdf)\s*(\[[^\]]*\])?\s*\{[^}]*\.\.`, "ruta con '..' no permitida"),
	makeRule(`\\input\s*\|`, "pipe en input no permitido"),
	makeRule(`\\catcode`, "catcode no permitido"),
	makeRule(`\\csname\s*(write|immediate|openout|read|input)`, "construcción sospechosa no permitida"),
}

var typstRules = []validationRule{
	makeRule(`\bplugin\s*\(`, "plugins WASM no permitidos"),
	makeRule(`\bread\s*\(`, "read() no permitido"),
	makeRule(`\b(image|include|csv|json|yaml|toml|xml|cbor|bibliography)\s*\(\s*"[^"]*(\.\.|^/)`, "ruta con '..' no permitida"),
	makeRule(`\b(image|include|csv|json|yaml|toml|xml|cbor|bibliography|read)\s*\(\s*"/`, "ruta absoluta no permitida"),
	makeRule(`@local/`, "paquetes locales no permitidos"),
}

var typstPkgRef = regexp.MustCompile(`@([A-Za-z0-9_-]+)/([A-Za-z0-9._-]*)(?::([A-Za-z0-9._-]+))?`)

var (
	semOnce  sync.Once
	typstSem chan struct{}
	latexSem chan struct{}
)

func initSemaphores() {
	semOnce.Do(func() {
		typstSem = make(chan struct{}, EnvInt("CV_MAX_CONCURRENT_TYPST", 2))
		latexSem = make(chan struct{}, EnvInt("CV_MAX_CONCURRENT_LATEX", 1))
	})
}

func acquireCompilerSlot(ctx context.Context, engine string) (func(), error) {
	initSemaphores()
	sem := typstSem
	if engine == EngineLatex {
		sem = latexSem
	}

	select {
	case sem <- struct{}{}:
		return func() { <-sem }, nil
	case <-ctx.Done():
		return nil, errors.New("servidor ocupado compilando otros documentos, intenta de nuevo en unos segundos")
	}
}

func typstPackageCache() string {
	if d := strings.TrimSpace(os.Getenv("TYPST_PACKAGE_CACHE_PATH")); d != "" {
		return d
	}
	if d, err := os.UserCacheDir(); err == nil {
		return filepath.Join(d, "typst", "packages")
	}
	return ""
}

func validateTypstPackages(content string) error {
	for _, m := range typstPkgRef.FindAllStringSubmatch(content, -1) {
		ns, name, ver := m[1], m[2], m[3]
		if ns != "preview" {
			continue
		}
		if name == "" || ver == "" {
			return errors.New("paquete de Typst inválido (usa @preview/nombre:versión)")
		}
		dir := filepath.Join(typstPackageCache(), "preview", name, ver)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			return fmt.Errorf("paquete @preview/%s:%s no está instalado en el servidor", name, ver)
		}
	}
	return nil
}

func ValidateSource(engine string, content string) error {
	if len(content) > MaxSourceBytes {
		return fmt.Errorf("el documento excede %d bytes", MaxSourceBytes)
	}
	if strings.ContainsRune(content, 0) {
		return errors.New("el documento contiene bytes nulos")
	}

	var rules []validationRule
	switch engine {
	case EngineLatex:
		rules = latexRules
	case EngineTypst:
		rules = typstRules
	default:
		return fmt.Errorf("motor no soportado: %s", engine)
	}

	for _, ru := range rules {
		if ru.re.MatchString(content) {
			return errors.New(ru.msg)
		}
	}

	if engine == EngineTypst {
		return validateTypstPackages(content)
	}
	return nil
}

type limitedBuffer struct {
	buf bytes.Buffer
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if rem := maxLogBytes - l.buf.Len(); rem > 0 {
		if len(p) > rem {
			l.buf.Write(p[:rem])
		} else {
			l.buf.Write(p)
		}
	}
	return len(p), nil
}

func compilerBinary(engine string) string {
	if engine == EngineLatex {
		if v := strings.TrimSpace(os.Getenv("LATEX_BIN")); v != "" {
			return v
		}
		return "pdflatex"
	}
	if v := strings.TrimSpace(os.Getenv("TYPST_BIN")); v != "" {
		return v
	}
	return "typst"
}

func compilerArgs(engine string, jobDir string, srcName string) ([]string, error) {
	bin := compilerBinary(engine)
	switch engine {
	case EngineTypst:
		return []string{bin, "compile", "--root", jobDir, srcName, "main.pdf"}, nil
	case EngineLatex:
		return []string{bin, "-interaction=nonstopmode", "-halt-on-error", "-no-shell-escape", srcName}, nil
	default:
		return nil, fmt.Errorf("motor no soportado: %s", engine)
	}
}

func RunCompiler(parentCtx context.Context, engine string, jobDir string, srcName string) (string, error) {
	release, err := acquireCompilerSlot(parentCtx, engine)
	if err != nil {
		return "", err
	}
	defer release()

	ctx, cancel := context.WithTimeout(parentCtx, CompileTimeout)
	defer cancel()

	return runCompilerOS(ctx, engine, jobDir, srcName)
}
