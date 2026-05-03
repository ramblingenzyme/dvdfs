package main

import (
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/hugelgupf/p9/fsimpl/readdir"
	"github.com/hugelgupf/p9/p9"
)

type Root struct {
	baseDir
	exports map[string]*ExportDir
	clone   p9.QID
	nextID  uint32

	mu sync.Mutex
}

func NewRoot() *Root {
	root := &Root{
		baseDir: newBaseDir(),
		nextID:  0,
		exports: make(map[string]*ExportDir),
		clone:   qidGenerator.Get(p9.TypeRegular),
	}

	return root
}

func (r *Root) Attach() (p9.File, error) {
	return r, nil
}

func (r *Root) add() string {
	r.mu.Lock()
	defer r.mu.Unlock()

	atomic.AddUint32(&r.nextID, 1)
	name := strconv.Itoa(int(r.nextID))
	r.exports[name] = NewExportDir(name, r.remove)

	return name
}

func (r *Root) remove(id string) {
	r.mu.Lock()
	delete(r.exports, id)
	r.mu.Unlock()
}

func (r *Root) Walk(names []string) ([]p9.QID, p9.File, error) {
	if len(names) == 0 {
		return []p9.QID{r.qid}, r, nil
	}

	if names[0] == "clone" {
		return []p9.QID{r.clone}, NewClone(
			r.clone,
			r.add,
		), nil
	}

	d, ok := r.exports[names[0]]

	if ok {
		return []p9.QID{d.qid}, d, nil
	}

	return nil, nil, syscall.ENOENT
}

func (r *Root) Readdir(offset uint64, count uint32) (p9.Dirents, error) {
	c := len(r.exports) + 1
	names := make([]string, 0, c)
	qids := make(map[string]p9.QID)

	for k, v := range r.exports {
		names = append(names, k)
		qids[k] = v.qid
	}

	names = append(names, "clone")
	qids["clone"] = r.clone

	return readdir.Readdir(offset, count, names, qids)
}
