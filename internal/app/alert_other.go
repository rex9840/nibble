//go:build !windows

package app

func alert(string) {} // the terminal or system log has the error
