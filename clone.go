package main

import (
	"io"
	"sync"
	"syscall"

	"github.com/hugelgupf/p9/fsimpl/templatefs"
	"github.com/hugelgupf/p9/p9"
)

type Clone struct {
	templatefs.NoopFile
	qid p9.QID
	add func() string

	mu      sync.Mutex
	content []byte // filled on Open, served by ReadAt
}

func NewClone(qid p9.QID, add func() string) *Clone {
	return &Clone{
		qid: qid,
		add: add,
	}
}

func (c *Clone) Walk(names []string) ([]p9.QID, p9.File, error) {
	if len(names) > 0 {
		return nil, nil, syscall.ENOENT
	}

	return []p9.QID{c.qid}, &Clone{qid: c.qid, add: c.add}, nil
}

func (c *Clone) GetAttr(attr p9.AttrMask) (p9.QID, p9.AttrMask, p9.Attr, error) {
	return c.qid, p9.AttrMask{Mode: true}, p9.Attr{
		Mode: p9.ModeRegular | 0444,
	}, nil
}

func (c *Clone) Open(mode p9.OpenFlags) (p9.QID, uint32, error) {
	if mode != p9.ReadOnly {
		return p9.QID{}, 0, syscall.EACCES
	}

	if c.content != nil {
		return p9.QID{}, 0, syscall.EINVAL
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.content = []byte(c.add())

	return c.qid, 4096, nil
}

func (c *Clone) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.content = nil

	return nil
}

// func (c *Clone) StatFS() (p9.FSStat, error)                                     {}

func (c *Clone) ReadAt(buf []byte, offset int64) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.content == nil {
		return 0, syscall.EBADF
	}

	if offset >= int64(len(c.content)) {
		return 0, io.EOF
	}

	return copy(buf, c.content[offset:]), nil
}
