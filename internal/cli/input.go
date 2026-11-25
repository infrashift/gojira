package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// stdinArg is the argument that reads from standard input.
const stdinArg = "-"

// readSource reads data from a path, "@path", or "-" for standard input.
// An empty argument gives no data and no error.
func (a *App) readSource(arg, flag string) ([]byte, error) {
	assert.That(a != nil, "app must not be nil")
	assert.That(flag != "", "flag name must not be empty")
	clean := strings.TrimSpace(arg)
	if clean == "" {
		return nil, nil
	}
	if len(clean) > maxPathBytes {
		return nil, fmt.Errorf("%w: --%s path exceeds %d bytes", errCLI, flag, maxPathBytes)
	}
	if clean == stdinArg {
		return a.readStdin(flag)
	}
	path := strings.TrimPrefix(clean, "@")
	if path == "" {
		return nil, fmt.Errorf("%w: --%s needs a path after @", errCLI, flag)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxBodyBytes {
		return nil, fmt.Errorf("%w: --%s file exceeds %d bytes", errCLI, flag, maxBodyBytes)
	}
	return os.ReadFile(path)
}

// readStdin reads standard input up to maxBodyBytes.
func (a *App) readStdin(flag string) ([]byte, error) {
	assert.That(a != nil && a.Stdin != nil, "app and stdin must not be nil")
	assert.That(maxBodyBytes > 0, "body limit must stay positive")
	data, err := io.ReadAll(io.LimitReader(a.Stdin, maxBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxBodyBytes {
		return nil, fmt.Errorf("%w: --%s input exceeds %d bytes", errCLI, flag, maxBodyBytes)
	}
	return data, nil
}

// readBody returns Markdown from an inline flag or a file flag.
// An inline value of "-" and a file value of "-" read standard input.
func (a *App) readBody(inline, file, flag string) (string, error) {
	assert.That(a != nil, "app must not be nil")
	assert.That(flag != "", "flag name must not be empty")
	if strings.TrimSpace(file) != "" {
		if strings.TrimSpace(inline) != "" {
			return "", fmt.Errorf("%w: give --%s or --%s-file, not both", errCLI, flag, flag)
		}
		data, err := a.readSource(file, flag+"-file")
		return string(data), err
	}
	if strings.TrimSpace(inline) == stdinArg {
		data, err := a.readStdin(flag)
		return string(data), err
	}
	if len(inline) > maxBodyBytes {
		return "", fmt.Errorf("%w: --%s exceeds %d bytes", errCLI, flag, maxBodyBytes)
	}
	return inline, nil
}
