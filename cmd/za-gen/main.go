package main

import (
	"flag"
	"log"
)

func main() {
	dir := flag.String("dir", ".", "Target module or workspace directory to scan")
	tags := flag.String("tags", "ulidstr", "Comma-separated build tags passed to go/packages")
	outName := flag.String("out", "za_fields_tables_gen.go", "Generated filename per package")
	buildTag := flag.String("buildtag", "", "Optional //go:build tag to emit at the top of generated files")
	flag.Parse()

	if err := GenerateFieldsAndTables(GenOptions{
		Dir:      *dir,
		Tags:     *tags,
		OutFile:  *outName,
		BuildTag: *buildTag,
	}); err != nil {
		log.Fatal(err)
	}
}
