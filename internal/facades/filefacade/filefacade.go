// Copyright 2026 The MathWorks, Inc.

package filefacade

import "path/filepath"

type FileFacade struct {
}

func New() *FileFacade {
	return &FileFacade{}
}

func (ff *FileFacade) EvalSymlinks(path string) (string, error) {
	return filepath.EvalSymlinks(path)
}

func (ff *FileFacade) Glob(pattern string) ([]string, error) {
	return filepath.Glob(pattern)
}
