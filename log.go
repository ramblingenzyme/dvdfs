package main

import (
	"io"
	"sync"
	"syscall"

	"github.com/hugelgupf/p9/fsimpl/templatefs"
	"github.com/hugelgupf/p9/p9"
)

// TODO: look at making this a pipe or work like a pipe?
type LogFile struct {
	templatefs.NoopFile
	qid p9.QID
	mu  sync.Mutex
	buf []byte
}

func NewLogFile() *LogFile {
	return &LogFile{
		qid: qidGenerator.Get(p9.TypeRegular),
	}
}

func (l *LogFile) Write(p []byte) (int, error) {
	l.mu.Lock()
	l.buf = append(l.buf, p...)
	l.mu.Unlock()
	return len(p), nil
}

func (l *LogFile) Walk(names []string) ([]p9.QID, p9.File, error) {
	if len(names) > 0 {
		return nil, nil, syscall.ENOENT
	}
	return []p9.QID{l.qid}, l, nil
}

func (l *LogFile) GetAttr(req p9.AttrMask) (p9.QID, p9.AttrMask, p9.Attr, error) {
	l.mu.Lock()
	size := uint64(len(l.buf))
	l.mu.Unlock()
	return l.qid,
		p9.AttrMask{Mode: true, Size: true},
		p9.Attr{Mode: p9.ModeRegular | 0444, Size: size},
		nil
}

func (l *LogFile) Open(mode p9.OpenFlags) (p9.QID, uint32, error) {
	if mode != p9.ReadOnly {
		return p9.QID{}, 0, syscall.EACCES
	}
	return l.qid, 4096, nil
}

func (l *LogFile) ReadAt(buf []byte, offset int64) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if offset >= int64(len(l.buf)) {
		return 0, io.EOF
	}
	return copy(buf, l.buf[offset:]), nil
}
