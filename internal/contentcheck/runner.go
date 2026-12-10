package contentcheck

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/infrashift/gojira/internal/assert"
)

const (
	maxStderrBytes = 512
	waitDelay      = time.Second
)

// Command describes one tool process.
// Bin is a tool name or a path. Dir is the work directory of the process.
// MaxOutput limits the bytes that the runner keeps from stdout.
type Command struct {
	Bin       string
	Args      []string
	Dir       string
	MaxOutput int64
}

// Output holds the result of one tool process.
type Output struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner starts a tool process and waits for it.
// Run returns an error only when the process cannot start or finish:
// ErrToolNotFound, ErrTimeout, ErrOutputLimit, or a context error.
// A nonzero exit status is not an error. Output.ExitCode holds it.
type Runner interface {
	Run(ctx context.Context, cmd Command) (Output, error)
}

// ExecRunner runs tools as local processes with os/exec.
type ExecRunner struct{}

// Run starts cmd, keeps at most cmd.MaxOutput bytes of stdout, and waits.
func (ExecRunner) Run(ctx context.Context, cmd Command) (Output, error) {
	assert.That(ctx != nil, "context must not be nil")
	assert.That(cmd.Bin != "" && cmd.MaxOutput > 0, "command must have a binary and an output limit")
	path, err := resolveBin(cmd.Bin)
	if err != nil {
		return Output{}, err
	}
	stdout := &limitBuffer{max: cmd.MaxOutput}
	stderr := &limitBuffer{max: maxStderrBytes, quiet: true}
	// The config sets the tool path. The checker sets fixed flags and one file name.
	proc := exec.CommandContext(ctx, path, cmd.Args...) //nolint:gosec // G204: see the comment above.
	proc.Dir = cmd.Dir
	proc.Stdout = stdout
	proc.Stderr = stderr
	proc.WaitDelay = waitDelay
	runErr := proc.Run()
	out := Output{Stdout: stdout.buf, Stderr: stderr.buf}
	if stdout.overflow {
		return out, fmt.Errorf("%w: more than %d bytes", ErrOutputLimit, cmd.MaxOutput)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return out, contextError(ctxErr)
	}
	if runErr == nil {
		return out, nil
	}
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		out.ExitCode = exitErr.ExitCode()
		return out, nil
	}
	assert.That(runErr != nil, "run error must be set here")
	return out, fmt.Errorf("contentcheck: run %s: %w", filepath.Base(path), runErr)
}

func contextError(err error) error {
	assert.That(err != nil, "context error must be set")
	assert.That(ErrTimeout != "", "timeout error must stay set")
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrTimeout, err)
	}
	return err
}

// NotFoundError tells where the runner looked for a tool. It matches ErrToolNotFound.
type NotFoundError struct {
	Detail string
}

// Error returns the sentinel text and the detail.
func (e *NotFoundError) Error() string {
	assert.That(e != nil, "not-found error must not be nil")
	assert.That(len(ErrToolNotFound) > 0, "sentinel must stay set")
	return string(ErrToolNotFound) + ": " + e.Detail
}

// Is reports whether target is ErrToolNotFound.
func (e *NotFoundError) Is(target error) bool {
	assert.That(e != nil, "not-found error must not be nil")
	assert.That(len(ErrToolNotFound) > 0, "sentinel must stay set")
	return target == ErrToolNotFound //nolint:errorlint // Is compares the target itself.
}

// resolveBin finds a tool. A name without a slash comes from PATH and then
// from $HOME/.local/bin.
func resolveBin(bin string) (string, error) {
	assert.That(bin != "", "binary name must not be empty")
	if strings.ContainsRune(bin, filepath.Separator) {
		return checkExecutable(bin)
	}
	path, err := exec.LookPath(bin)
	if err == nil {
		return path, nil
	}
	home, herr := os.UserHomeDir()
	if herr != nil || home == "" {
		return "", &NotFoundError{Detail: "no " + bin + " in PATH"}
	}
	local := filepath.Join(home, ".local", "bin")
	if _, serr := os.Stat(filepath.Join(local, bin)); errors.Is(serr, fs.ErrNotExist) {
		return "", &NotFoundError{Detail: "no " + bin + " in PATH or in " + local}
	}
	assert.That(home != "", "home directory must be set here")
	return checkExecutable(filepath.Join(local, bin))
}

func checkExecutable(path string) (string, error) {
	assert.That(path != "", "path must not be empty")
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", &NotFoundError{Detail: path + " does not exist"}
	}
	if err != nil {
		return "", fmt.Errorf("contentcheck: stat tool: %w", err)
	}
	if info.IsDir() || info.Mode().Perm()&0o111 == 0 {
		return "", &NotFoundError{Detail: path + " is not executable"}
	}
	assert.That(!info.IsDir(), "tool path must not be a directory")
	return path, nil
}

// limitBuffer keeps at most max bytes. A quiet buffer drops extra bytes.
// A strict buffer reports an error, so the process stops early.
type limitBuffer struct {
	buf      []byte
	max      int64
	overflow bool
	quiet    bool
}

func (b *limitBuffer) Write(p []byte) (int, error) {
	assert.That(b != nil, "buffer must not be nil")
	assert.That(b.max > 0, "buffer limit must be positive")
	room := b.max - int64(len(b.buf))
	if int64(len(p)) <= room {
		b.buf = append(b.buf, p...)
		return len(p), nil
	}
	if room > 0 {
		b.buf = append(b.buf, p[:room]...)
	}
	if b.quiet {
		return len(p), nil
	}
	b.overflow = true
	return 0, ErrOutputLimit
}
