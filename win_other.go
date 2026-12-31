//go:build !windows

package main

// Only so Pallas can be built and tested away from Windows.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func documents() string                    { h, _ := os.UserHomeDir(); return filepath.Join(h, "Documents") }
func openWindow(url, profile string) error { fmt.Println(url); return nil }
func nameWindows()                         {}
func bringForward()                        {}
func showInFolder(p string)                { fmt.Println("show", p) }
func showError(s string)                   { fmt.Fprintln(os.Stderr, s) }
func quiet(*exec.Cmd)                      {}
func openSettings(p string)                { fmt.Println("settings", p) }
func openWeb(string) {}
