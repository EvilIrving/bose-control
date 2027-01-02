package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	registerWidgetActionHandler()
	opts := []nsgo.Option{
		nsgo.WindowSize(840, 624),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: 393, MinHeight: 520}),
	}
	opts = append(opts, platformRunOptions()...)
	nsgo.Run(App, opts...)
}
