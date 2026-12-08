// Command sptest-fetch downloads (or finds in the cache) a SourceMod toolchain
// and optionally compiles a plugin with it.
//
//	sptest-fetch 1.12
//	sptest-fetch 1.12 plugin.sp plugin.smx
package main

import (
	"fmt"
	"os"

	"github.com/MoonlyDays/sptest/pkg/toolchain"
)

func main() {
	if len(os.Args) != 2 && len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: sptest-fetch <sm-version> [src.sp out.smx]")
		os.Exit(2)
	}
	tc, err := toolchain.Fetch(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("build:   ", tc.Build())
	fmt.Println("spcomp:  ", tc.CompilerPath())
	fmt.Println("includes:", tc.IncludeDir())
	if len(os.Args) == 4 {
		if err = tc.Compile(os.Args[2], os.Args[3]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("compiled:", os.Args[3])
	}
}
