package main

import (
	"strings"
	"sync"
	"syscall"

	"github.com/hugelgupf/p9/fsimpl/templatefs"
	"github.com/hugelgupf/p9/p9"
)

type CtlFile struct {
	templatefs.NoopFile
	qid    p9.QID
	handle func(cmd string, args []string) error

	mu   sync.Mutex
	open bool
}

func NewCtlFile(fn func(cmd string, args []string) error) *CtlFile {
	return &CtlFile{
		qid:    qidGenerator.Get(p9.TypeAppendOnly),
		handle: fn,
	}
}

func (c *CtlFile) Walk(names []string) ([]p9.QID, p9.File, error) {
	if len(names) > 0 {
		return nil, nil, syscall.ENOENT
	}
	return []p9.QID{c.qid}, &CtlFile{qid: c.qid, handle: c.handle}, nil
}

func (c *CtlFile) Open(mode p9.OpenFlags) (p9.QID, uint32, error) {
	if mode == p9.ReadOnly {
		return p9.QID{}, 0, syscall.EACCES
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.open {
		return p9.QID{}, 0, syscall.EBUSY
	}

	c.open = true
	return c.qid, 0, nil
}

func (c *CtlFile) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.open = false
	return nil
}

func (c *CtlFile) GetAttr(p9.AttrMask) (p9.QID, p9.AttrMask, p9.Attr, error) {
	return c.qid, p9.AttrMask{Mode: true}, p9.Attr{
		Mode: p9.ModeRegular | 0222,
	}, nil
}

func (c *CtlFile) WriteAt(p []byte, offset int64) (int, error) {
	c.mu.Lock()
	if !c.open {
		c.mu.Unlock()
		return 0, syscall.EBADF
	}
	handler := c.handle
	c.mu.Unlock()

	line := strings.TrimRight(string(p), "\n")
	if line == "" {
		return len(p), nil
	}

	fields := strings.Fields(line)
	if len(fields) == 0 {
		return len(p), nil
	}

	if err := handler(fields[0], fields[1:]); err != nil {
		return 0, err
	}

	return len(p), nil
}
