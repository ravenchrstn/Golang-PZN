package main

import (
	"embed"
	"fmt"
)

//go:embed version.txt
var version string

//go:embed version.txt
// var logo []byte

//go:embed files/*.txt
var path embed.FS

func main() {
	fmt.Println(version)

	dirEntries, _ := path.ReadDir("files")
	for _, entry := range dirEntries {
		if !entry.IsDir() {
			fmt.Println(entry.Name())
			content, _ := path.ReadFile("files/" + entry.Name())
			fmt.Println("Content " + entry.Name() + ": " + string(content))
		}
	}
}
