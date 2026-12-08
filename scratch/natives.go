//go:build ignore

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/MoonlyDays/sptest/pkg/smx"
	"github.com/MoonlyDays/sptest/pkg/toolchain"
)

func main() {
	tc, err := toolchain.Fetch("1.12")
	if err != nil { panic(err) }
	var dirs []string
	for _, u := range []string{
		"https://github.com/FlaminSarge/tf2attributes/releases/latest/download/tf2attributes.inc",
		"https://github.com/nosoop/SM-TFEconData/releases/latest/download/tf_econ_data.inc",
		"https://raw.githubusercontent.com/asherkin/TF2Items/master/pawn/tf2items.inc",
	} {
		d, err := toolchain.FetchInclude(u)
		if err != nil { panic(err) }
		dirs = append(dirs, d)
	}
	if err := tc.Compile(os.Args[1], os.Args[2], dirs...); err != nil { panic(err) }
	im, err := smx.ParseFile(os.Args[2])
	if err != nil { panic(err) }
	fmt.Println(strings.Join(im.Natives(), "\n"))
	var pubs []string
	for _, p := range im.Publics() { pubs = append(pubs, p.Name) }
	fmt.Println("PUBLICS:", strings.Join(pubs, " "))
}
