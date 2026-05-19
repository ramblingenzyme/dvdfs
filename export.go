package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"

	"github.com/hugelgupf/p9/fsimpl/readdir"
	"github.com/hugelgupf/p9/p9"
)

type fileEntry struct {
	qid  p9.QID
	file p9.File
}

type ExportDir struct {
	baseDir
	ctl    p9.QID
	log    *LogFile
	mkvs   *DynDir
	id     string
	device string
	output string
	info   *DVDInfo
	remove func(string)

	mu    sync.Mutex
	files map[string]fileEntry
}

func NewExportDir(id string, fn func(string)) *ExportDir {
	return &ExportDir{
		baseDir: newBaseDir(),
		log:     NewLogFile(),
		mkvs:    newDynDir(),
		ctl:     qidGenerator.Get(p9.TypeAppendOnly),
		id:      id,
		remove:  fn,
		files:   make(map[string]fileEntry),
	}
}

func (d *ExportDir) addFile(name string, qid p9.QID, file p9.File) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.files[name] = fileEntry{qid: qid, file: file}
}

func checkWritableDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return syscall.ENOTDIR
	}
	f, err := os.CreateTemp(path, "")
	if err != nil {
		return err
	}
	f.Close()
	os.Remove(f.Name())
	return nil
}

func resolveTitle(info *DVDInfo, args []string) (int, error) {
	if len(args) >= 1 {
		n, err := strconv.Atoi(args[0])
		if err != nil {
			return 0, syscall.EINVAL
		}
		return n, nil
	}
	if info != nil {
		for _, t := range info.Titles {
			if t.Main {
				return t.Number, nil
			}
		}
	}
	return 0, syscall.EINVAL
}

func (d *ExportDir) Handle(cmd string, args []string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	switch cmd {
	case "device":
		if len(args) != 1 {
			return syscall.EINVAL
		}
		d.device = args[0]
		f := NewOSFile(d.device)
		d.files["dev"] = fileEntry{qid: f.qid, file: f}
	case "output":
		if len(args) != 1 {
			return syscall.EINVAL
		}
		if err := checkWritableDir(args[0]); err != nil {
			return err
		}
		d.output = args[0]
		f := NewStaticFile([]byte(args[0]))
		d.files["output"] = fileEntry{qid: f.qid, file: f}
	case "info":
		if d.device == "" {
			return syscall.EINVAL
		}
		info, err := dvdInfo(d.device, d.log)
		if err != nil {
			return err
		}
		d.info = info
		f := NewStaticFile(info.Bytes())
		d.files["info"] = fileEntry{qid: f.qid, file: f}
	case "backup":
		if d.device == "" || d.output == "" {
			return syscall.EINVAL
		}
		go backupDVD(d.device, d.output, d.log)
	case "mkv":
		if d.output == "" {
			return syscall.EINVAL
		}
		title, err := resolveTitle(d.info, args)
		if err != nil {
			return err
		}
		chapter := 0
		if len(args) >= 2 {
			chapter, _ = strconv.Atoi(args[1])
		}
		vob := filepath.Join(d.output, d.info.Name, "VIDEO_TS",
			fmt.Sprintf("VTS_%02d_%d.VOB", title, chapter))
		out := filepath.Join(d.output, d.info.Name,
			fmt.Sprintf("%s_%d.mkv", d.info.Name, title))
		go func() {
			if err := mergeMKV(vob, out, d.log); err != nil {
				fmt.Fprintf(d.log, "error: %v\n", err)
				return
			}
			osf := NewOSFile(out)
			d.mkvs.Add(filepath.Base(out), osf.qid, osf)
		}()
	case "close":
		d.remove(d.id)
	default:
		return syscall.EINVAL
	}

	return nil
}

func (d *ExportDir) Walk(names []string) ([]p9.QID, p9.File, error) {
	if len(names) == 0 {
		return []p9.QID{d.qid}, d, nil
	}

	switch names[0] {
	case "ctl":
		return []p9.QID{d.ctl}, NewCtlFile(d.Handle), nil
	case "log":
		return []p9.QID{d.log.qid}, d.log, nil
	case "mkvs":
		return []p9.QID{d.mkvs.qid}, d.mkvs, nil
	default:
		d.mu.Lock()
		e, ok := d.files[names[0]]
		d.mu.Unlock()
		if ok {
			return []p9.QID{e.qid}, e.file, nil
		}
		return nil, nil, syscall.ENOENT
	}
}

func (d *ExportDir) Readdir(offset uint64, count uint32) (p9.Dirents, error) {
	d.mu.Lock()
	names := make([]string, 0, len(d.files)+3)
	qids := make(map[string]p9.QID, len(d.files)+3)

	names = append(names, "ctl", "log", "mkvs")
	qids["ctl"] = d.ctl
	qids["log"] = d.log.qid
	qids["mkvs"] = d.mkvs.qid

	for name, e := range d.files {
		names = append(names, name)
		qids[name] = e.qid
	}
	d.mu.Unlock()

	return readdir.Readdir(offset, count, names, qids)
}
