//go:build !windows

package main

func enableANSI() bool { return true }

func ownsConsole() bool { return false }
