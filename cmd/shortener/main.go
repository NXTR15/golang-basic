package main

import (
	"fmt"
	"io"
	"os"

	"github.com/NXTR15/golang-basic/internal/shortener"
)

// Package only Variable (private variable)
var appName = "url-shortener"

// Version variable (public variable)
const Version = "0.1.0"

// Use io.Writer to define where to output the print result (Stderr, Stdout, or file)
func writeLog(w io.Writer, url string, reason string) {
	fmt.Fprintf(w, "url=%s len=%d reason=%s\n", url, len(url), reason)
}

func main() {
	var argument = os.Args[1:]

	for i, v := range os.Args {
		fmt.Printf("[%d] %q\n", i, v)
	}

	if len(argument) < 1 {
		writeLog(os.Stderr, appName, "butuh 1 argumen (url)")
		fmt.Fprintf(os.Stderr, "butuh 1 argumen (url)\n")
		os.Exit(1)
	}

	url := argument[0]

	store := shortener.NewMemoryStore()
	link := shortener.Link{Code: "X31", URL: url}

	if err := store.Create(link); err != nil {
		writeLog(os.Stderr, url, err.Error())
		os.Exit(1)
	}

	found, err := store.Find("X31")
	if err != nil {
		writeLog(os.Stderr, url, err.Error())
		os.Exit(1)
	}

	fmt.Fprintf(os.Stdout, "%+v short=%s\n", found, found.GetShortURL())
}
