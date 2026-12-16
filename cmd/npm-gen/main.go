// Copyright 2026 The MathWorks, Inc.

package main

import (
	"fmt"
	"os"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/npm/binaryversion"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/npm/npmtarball"
	"github.com/matlab/matlab-mcp-server/internal/facades/osfacade"
)

func main() {
	tarball := npmtarball.New(binaryversion.New(osfacade.New()))
	if err := tarball.Run(os.Stdout, os.Stderr, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "npm-gen: %v\n", err)
		os.Exit(1)
	}
}
