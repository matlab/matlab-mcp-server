// Copyright 2026 The MathWorks, Inc.

package linkresolver

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/matlab/matlab-mcp-server/internal/facades/osfacade"
)

// Windows follows at most 63 reparse points on a path, so needing more hops
// than that means the junctions form a loop.
const maxJunctionHops = 63

var ErrTooManyJunctions = errors.New("too many junctions")

type OSLayer interface {
	Lstat(name string) (osfacade.FileInfo, error)
	Readlink(name string) (string, error)
}

type FileLayer interface {
	EvalSymlinks(path string) (string, error)
}

type Resolver struct {
	osLayer   OSLayer
	fileLayer FileLayer
}

func New(
	osLayer OSLayer,
	fileLayer FileLayer,
) *Resolver {
	return &Resolver{
		osLayer:   osLayer,
		fileLayer: fileLayer,
	}
}

func (r *Resolver) Resolve(path string) (string, error) {
	// EvalSymlinks does not follow Windows junctions: it fails when a junction
	// is inside the path, and returns the path unchanged when a junction is its
	// last element.
	current := path
	for range maxJunctionHops {
		resolved, err := r.fileLayer.EvalSymlinks(current)
		if err != nil {
			// Clean only in this branch: EvalSymlinks applies a ".." after a
			// symlink to the symlink's target, which Clean would undo, while
			// Windows applies ".." to the path text, as Clean does.
			cleaned := filepath.Clean(current)
			junction := cleaned
			target, isJunction := r.junctionTarget(junction)
			for !isJunction && filepath.Dir(junction) != junction {
				junction = filepath.Dir(junction)
				target, isJunction = r.junctionTarget(junction)
			}

			if !isJunction {
				return "", err
			}

			current = filepath.Join(target, strings.TrimPrefix(cleaned, junction))
			continue
		}

		target, isJunction := r.junctionTarget(resolved)
		if !isJunction {
			return resolved, nil
		}

		current = filepath.Clean(target)
	}

	return "", ErrTooManyJunctions
}

func (r *Resolver) junctionTarget(path string) (string, bool) {
	info, err := r.osLayer.Lstat(path)
	if err != nil {
		return "", false
	}

	if info.Mode().Type()&fs.ModeIrregular == 0 {
		return "", false
	}

	target, err := r.osLayer.Readlink(path)
	if err != nil {
		return "", false
	}

	return target, true
}
