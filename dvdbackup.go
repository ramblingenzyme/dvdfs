package main

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type DVDTitle struct {
	Number   int
	Chapters int
	Main     bool
}

type DVDInfo struct {
	Name   string
	Titles map[int]DVDTitle
}

var (
	dvdNameRe      = regexp.MustCompile(`DVD-Video information of the DVD with title "([^"]+)"`)
	lsdvdTitleRe   = regexp.MustCompile(`(?m)^Title: (\d+), Length: \S+ Chapters: (\d+),`)
	lsdvdLongestRe = regexp.MustCompile(`(?m)^Longest track: (\d+)`)
)

func runCommand(c *exec.Cmd, w io.Writer, logStdout bool) ([]byte, error) {
	fmt.Fprintf(w, "$ %s\n", strings.Join(c.Args, " "))
	c.Stderr = w
	if logStdout {
		c.Stdout = w
		return nil, c.Run()
	}

	return c.Output()
}

func dvdInfo(device string, w io.Writer) (*DVDInfo, error) {
	name, err := dvdbackupName(device, w)
	if err != nil {
		return nil, err
	}

	info, err := lsdvdInfo(device, w)
	if err != nil {
		return nil, err
	}

	info.Name = name
	return info, nil
}

func dvdbackupName(device string, w io.Writer) (string, error) {
	c := exec.Command("dvdbackup", "-I", "-i", device)
	out, err := runCommand(c, w, false)
	if err != nil {
		return "", err
	}

	m := dvdNameRe.FindSubmatch(out)
	if m == nil {
		return "", nil
	}
	return string(m[1]), nil
}

func lsdvdInfo(device string, w io.Writer) (*DVDInfo, error) {
	c := exec.Command("lsdvd", device)
	out, err := runCommand(c, w, false)
	if err != nil {
		return nil, err
	}
	info := &DVDInfo{Titles: make(map[int]DVDTitle)}

	var longest int
	if m := lsdvdLongestRe.FindSubmatch(out); m != nil {
		longest, _ = strconv.Atoi(string(m[1]))
	}

	for _, m := range lsdvdTitleRe.FindAllSubmatch(out, -1) {
		number, _ := strconv.Atoi(string(m[1]))
		chapters, _ := strconv.Atoi(string(m[2]))
		info.Titles[number] = DVDTitle{Number: number, Chapters: chapters}
	}

	if t, ok := info.Titles[longest]; ok {
		t.Main = true
		info.Titles[longest] = t
	}

	return info, nil
}

func (info *DVDInfo) Bytes() []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "name %s\n", info.Name)
	for _, n := range slices.Sorted(func(yield func(int) bool) {
		for k := range info.Titles {
			yield(k)
		}
	}) {
		t := info.Titles[n]
		if t.Main {
			fmt.Fprintf(&buf, "title %d chapters %d main\n", t.Number, t.Chapters)
		} else {
			fmt.Fprintf(&buf, "title %d chapters %d\n", t.Number, t.Chapters)
		}
	}
	return buf.Bytes()
}

func backupDVD(device, outputDir string, w io.Writer) error {
	cmd := exec.Command("dvdbackup", "-i", device, "-o", outputDir, "-F", "-p")
	_, err := runCommand(cmd, w, true)

	return err
}

// MergeMKV merges a VOB file to MKV. path should be <movie>/VIDEO_TS/VTS_<track>_0.VOB
func mergeMKV(path, output string, w io.Writer) error {
	cmd := exec.Command("mkvmerge", "-o", output, path)
	_, err := runCommand(cmd, w, true)

	return err
}
