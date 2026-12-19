//go:build !windows

package main

import (
	"fmt"
	"os"
)

func fatal(msg string) { fmt.Fprintln(os.Stderr, msg); os.Exit(1) }

// runWindow on non-Windows just prints the URL (development mode).
func runWindow(url string, s *Server) {
	fmt.Println("Loomfly escuchando en", url)
	if os.Getenv("LOOMFLY_NOBROWSER") == "" {
		_ = OpenURL(url)
	}
	select {}
}
