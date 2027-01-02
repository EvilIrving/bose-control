//go:build !android

package main

import "github.com/nsgo-dev/nsgo"

func platformRunOptions() []nsgo.Option {
	return nil
}
