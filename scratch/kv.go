//go:build ignore

package main

import (
	"fmt"
	"os"

	"github.com/MoonlyDays/sptest/pkg/keyvalues"
)

func dump(n *keyvalues.Node, d int) {
	for _, c := range n.Children {
		if c.Section { fmt.Printf("%*s[%s]\n", d*2, "", c.Key); dump(c, d+1) } else { fmt.Printf("%*s%s = %q\n", d*2, "", c.Key, c.Value) }
	}
}
func main() {
	n, err := keyvalues.ParseFile(os.Args[1])
	if err != nil { panic(err) }
	dump(n, 0)
}
