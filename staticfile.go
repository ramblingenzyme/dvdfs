package main

import (
	"io"
	"syscall"

	"github.com/hugelgupf/p9/fsimpl/templatefs"
	"github.com/hugelgupf/p9/p9"
)

type StaticFile struct {
	templatefs.NoopFile
	qid  p9.QID
	data []byte
}

func NewStaticFile(data []byte) *StaticFile {
	return &StaticFile{
		qid:  qidGenerator.Get(p9.TypeRegular),
		data: data,
	}
}

func (f *StaticFile) Walk(names []string) ([]p9.QID, p9.File, error) {
	if len(names) > 0 {
		return nil, nil, syscall.ENOENT
	}
	return []p9.QID{f.qid}, f, nil
}

func (f *StaticFile) GetAttr(req p9.AttrMask) (p9.QID, p9.AttrMask, p9.Attr, error) {
	return f.qid,
		p9.AttrMask{Mode: true, Size: true},
		p9.Attr{Mode: p9.ModeRegular | 0444, Size: uint64(len(f.data))},
		nil
}

func (f *StaticFile) Open(mode p9.OpenFlags) (p9.QID, uint32, error) {
	if mode != p9.ReadOnly {
		return p9.QID{}, 0, syscall.EACCES
	}
	return f.qid, 4096, nil
}

func (f *StaticFile) Close() error {
	return nil
}

// func (f *StaticFile) StatFS() (p9.FSStat, error) { }

func (f *StaticFile) ReadAt(buf []byte, offset int64) (int, error) {
	if offset >= int64(len(f.data)) {
		return 0, io.EOF
	}
	return copy(buf, f.data[offset:]), nil
}
