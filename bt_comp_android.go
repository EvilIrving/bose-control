//go:build android

package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func platformRunOptions() []nsgo.Option {
	return []nsgo.Option{
		nsgo.Component(androidBtComponentName, func(*core.NativeContext) core.NativeComponent {
			return androidNativeBtComp{}
		}),
	}
}
