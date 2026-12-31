//go:build !windows && (!linux || !cgo || !desktop)

package main

import "log"

func playClip(string) { log.Print("Video requires a packaged desktop build") }

func roundMainWindow() {}
