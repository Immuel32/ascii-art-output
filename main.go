package main

import (
	"fmt"
	"os"
	"output/asciiart"
	"strings"
)

func usage() {
	fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
	fmt.Println()
	fmt.Println("EX: go run . --output=<fileName.txt> something standard")
}

func main() {
	if len(os.Args) == 3 {

		input := os.Args[1]
		bannerName := os.Args[2]

		banner, err := asciiart.LoadBanner("banners/" + bannerName)
		if err != nil {
			fmt.Println(err)
			return
		}
		art := asciiart.GenerateArt(input, banner)
		fmt.Print(art)
		return
	}

	var filename string

	if len(os.Args) == 4 {
		if !strings.HasPrefix(os.Args[1], "--output=") {
			usage()
			return
		}
		filename = strings.TrimPrefix(os.Args[1], "--output=")

		if filename == "" {
			usage()
			return
		}
		input := os.Args[2]
		bannerName := os.Args[3]

		banner, err := asciiart.LoadBanner("banners/" + bannerName)
		if err != nil {
			fmt.Println(err)
			return
		}
		art := asciiart.GenerateArt(input, banner)

		err = os.WriteFile(filename, []byte(art), 0644)
		if err != nil {
			fmt.Println("error writing file", err)
			return
		}
	}
	fmt.Printf("Text written to %s successfuly\n", filename)
}
