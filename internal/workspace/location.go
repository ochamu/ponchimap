package workspace

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// SamePath also compares files that do not yet exist, by the directories
// that contain them.
func SamePath(first, second string) bool { return locate(first).is(locate(second)) }

// CheckOutputDir ensures that the directory used by Join and MkdirAll
// still names the directory the caller supplied to Rename.
func CheckOutputDir(dir string) error {
	clean := filepath.Clean(dir)
	if clean == dir {
		return nil
	}
	if !SamePath(dir, clean) {
		return fmt.Errorf("ambiguous output directory %q", dir)
	}
	for {
		parent, name := split(dir)
		if name == ".." {
			// MkdirAll skips the component needed to cross ".." at rename time.
			if info, err := os.Stat(parent); err != nil || !info.IsDir() {
				return fmt.Errorf("cannot resolve output directory %q", dir)
			}
		}
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

// CheckPaths rejects output files that alias another path, double as
// directories or pass through a broken or cyclic link. Callers include
// temporary files in outputs and omit unused inputs or supply an empty path
// for them.
func CheckPaths(inputs, outputs []string) error {
	writes := make([]location, len(outputs))
	needed := make([]string, 0, len(inputs)+len(outputs))
	for i, path := range outputs {
		dir, name := split(path)
		if name == "" || name == "." || name == ".." {
			return fmt.Errorf("output path %q must end with a file name", path)
		}
		if err := CheckOutputDir(dir); err != nil {
			return err
		}
		needed = append(needed, dir)
		writes[i] = entry(path)
		if writes[i].existing == nil {
			return fmt.Errorf("cannot resolve output path %q", path)
		}
		for j, other := range writes[:i] {
			if writes[i].is(other) {
				return fmt.Errorf("output paths %q and %q refer to the same file", outputs[j], path)
			}
		}
	}

	// Save may unlink a temporary name. Check every name needed to reach
	// an input or output directory, including intermediate links that
	// EvalSymlinks would skip.
	needed = append(needed, inputs...)
	checked := make(map[string]bool)
	for len(needed) > 0 {
		path := needed[0]
		needed = needed[1:]
		for path != "" && !checked[path] {
			checked[path] = true
			at := entry(path)
			for i, write := range writes {
				if at.is(write) {
					return fmt.Errorf("output file %q would replace an input or a path needed by this command", outputs[i])
				}
			}
			parent, _ := split(path)
			if target, err := os.Readlink(path); err == nil {
				// A cyclic relative link can grow a fresh path at each step.
				if _, err := os.Stat(path); err != nil {
					return fmt.Errorf("cannot resolve link %q", path)
				}
				if !filepath.IsAbs(target) {
					target = parent + string(filepath.Separator) + target
				}
				needed = append(needed, target)
			}
			path = parent
		}
	}
	return nil
}

type location struct {
	existing fs.FileInfo
	rest     string
}

// entry is where a write to path lands. Save never follows a link at the
// last element of a path: it refuses one at a target and removes one at a
// temporary name. So a link there is a name in its directory, whether or not
// it leads anywhere.
func entry(path string) location {
	if info, err := os.Lstat(path); err != nil || info.Mode()&fs.ModeSymlink == 0 {
		return locate(path)
	}
	parent, name := split(path)
	at := locate(parent)
	at.rest = filepath.Join(at.rest, name)
	return at
}

func locate(path string) location {
	var rest string
	for {
		if info, err := os.Stat(path); err == nil {
			return location{info, rest}
		}
		if _, err := os.Lstat(path); err == nil {
			// Nothing can be made below a dangling or cyclic link.
			return location{}
		}
		parent, name := split(path)
		if parent == path {
			return location{}
		}
		rest = filepath.Join(name, rest)
		path = parent
	}
}

// split keeps the parent as it is written. Dir and Join clean away "link/.."
// before Stat can see which directory actually contains the file.
func split(path string) (parent, name string) {
	parent, name = filepath.Split(path)
	if parent == "" {
		parent = "."
	} else if len(parent) > len(filepath.VolumeName(parent))+1 {
		parent = parent[:len(parent)-1]
	}
	return parent, name
}

func (l location) is(other location) bool {
	// Until the file exists we cannot ask SameFile whether the volume
	// equates case or composed and decomposed spellings of the same name.
	return os.SameFile(l.existing, other.existing) && strings.EqualFold(norm.NFC.String(l.rest), norm.NFC.String(other.rest))
}
