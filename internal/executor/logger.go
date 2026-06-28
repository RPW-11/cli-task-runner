package executor

import (
	"bytes"
	"fmt"
	"io"
	"sync"
)

type CommandLogger struct {
	taskName string
	isError  bool
	mu       *sync.Mutex
	out      io.Writer
	buf      []byte
}

func (c *CommandLogger) format(line string) string {
	if c.isError {
		return fmt.Sprintf("\033[31m[ERROR]\033[0m \033[32m[%s]\033[0m %s\n", c.taskName, line)
	}
	return fmt.Sprintf("\033[32m[%s]\033[0m %s\n", c.taskName, line)
}

func (c *CommandLogger) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.buf = append(c.buf, p...)
	for {
		i := bytes.IndexByte(c.buf, '\n')
		if i < 0 {
			break
		}
		fmt.Fprint(c.out, c.format(string(c.buf[:i])))
		c.buf = c.buf[i+1:]
	}
	return len(p), nil
}

func (c *CommandLogger) Flush() {
	if len(c.buf) == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	fmt.Fprint(c.out, c.format(string(c.buf)))
	c.buf = c.buf[:0]
}
