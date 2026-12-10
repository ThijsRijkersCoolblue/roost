package main

import (
	"flag"

	"roost/storage"
)

func main() {
	path := flag.String("path", "~/", "Path to store and find data for the Space")
	flag.Parse()

	storage.StartSpace(*path)
}
