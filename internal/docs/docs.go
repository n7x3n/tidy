package docs

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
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
	printer(formatted)
}
func printer(text string) {
	lines := strings.Split(text, "\n")
	fmt.Print("\033[H\033[2J")
	for _, line := range lines {
		fmt.Println(line)
		time.Sleep(20 * time.Millisecond)
	}
}
