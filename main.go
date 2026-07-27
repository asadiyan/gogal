package main

import (
	"fmt"
	"os"
)

func main() {
	path := "."

	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	images, err := scanImages(path)

	if err != nil {
		panic(err)
	}

	for _, img := range images {
		fmt.Println(img.Path)
	}
}
