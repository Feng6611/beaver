//go:build !darwin

package main

import "os"

func terminal(_ *os.File) bool { return false }
