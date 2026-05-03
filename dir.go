package main

import (
	"sync"
	"syscall"

	"github.com/hugelgupf/p9/fsimpl/readdir"
	"github.com/hugelgupf/p9/fsimpl/templatefs"
	"github.com/hugelgupf/p9/p9"
)

type baseDir struct {
	templatefs.NoopFile
	qid p9.QID
}

func newBaseDir() baseDir {
	return baseDir{qid: qidGenerator.Get(p9.TypeDir)}
}

func (d baseDir) Open(mode p9.OpenFlags) (p9.QID, uint32, error) {
	return d.qid, 4096, nil
}

func (d baseDir) GetAttr(req p9.AttrMask) (p9.QID, p9.AttrMask, p9.Attr, error) {
	return d.qid,
		p9.AttrMask{Mode: true},
		p9.Attr{Mode: p9.ModeDirectory | 0555},
		nil
}

type DynDir struct {
	baseDir
	mu    sync.Mutex
	files map[string]fileEntry
}

func newDynDir() *DynDir {
	return &DynDir{
		baseDir: newBaseDir(),
		files:   make(map[string]fileEntry),
	}
}

func (d *DynDir) Add(name string, qid p9.QID, file p9.File) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.files[name] = fileEntry{qid: qid, file: file}
}

func (d *DynDir) Walk(names []string) ([]p9.QID, p9.File, error) {
	if len(names) == 0 {
		return []p9.QID{d.qid}, d, nil
	}
	d.mu.Lock()
	e, ok := d.files[names[0]]
	d.mu.Unlock()
	if !ok {
		return nil, nil, syscall.ENOENT
	}
	return []p9.QID{e.qid}, e.file, nil
}

func (d *DynDir) Readdir(offset uint64, count uint32) (p9.Dirents, error) {
	d.mu.Lock()
	names := make([]string, 0, len(d.files))
	qids := make(map[string]p9.QID, len(d.files))
	for name, e := range d.files {
		names = append(names, name)
		qids[name] = e.qid
	}
	d.mu.Unlock()
	return readdir.Readdir(offset, count, names, qids)
}
