// Copyright 2026 The MathWorks, Inc.

package npmpackage

import "io"

func ExtractForTest(r io.Reader, destDir string) (*Package, error) {
	return extract(r, destDir)
}
