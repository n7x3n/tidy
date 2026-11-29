package docs

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed docs.txt
var docsText string

func PrintDocs() {
	var ansiReplacer = strings.NewReplacer(
		"<b>", "\033[1m",
		"</b>", "\033[0m",
		"<i>", "\033[3m",
		"</i>", "\033[0m",
		"<u>", "\033[4m",
		"</u>", "\033[0m",
		"<cyan>", "\033[36m",
		"</cyan>", "\033[0m",
	)
	formatted := ansiReplacer.Replace(docsText)
	fmt.Println(formatted)
}
