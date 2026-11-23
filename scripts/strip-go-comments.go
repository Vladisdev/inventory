package main

import (
	"bytes"
	"flag"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
)

func main() {
	flag.Parse()
	for _, path := range flag.Args() {
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			log.Fatal(err)
		}

		var output bytes.Buffer
		if err := format.Node(&output, files, file); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(path, output.Bytes(), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
