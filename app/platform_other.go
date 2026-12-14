//go:build !android

package main

var certFile string

func platformInit(dataDir string) {}

func platformHW(hw *HW) {}
