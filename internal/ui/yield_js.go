package ui

import (
	"syscall/js"
	"time"
)

// wakeGap is long in the browser because background tabs only get timer callbacks about once a minute.
const wakeGap = 2 * time.Minute

var yieldPort = newYieldPort()

type yielder struct {
	port js.Value
	wake chan struct{}
}

// newYieldPort uses a MessageChannel because browsers throttle timers in background tabs but not messages.
func newYieldPort() *yielder {
	ch := js.Global().Get("MessageChannel").New()
	y := &yielder{port: ch.Get("port2"), wake: make(chan struct{}, 1)}
	ch.Get("port1").Set("onmessage", js.FuncOf(func(js.Value, []js.Value) any {
		y.wake <- struct{}{}
		return nil
	}))
	return y
}

// yieldToBrowser blocks briefly so the browser can paint; wasm goroutines never return to it otherwise.
func yieldToBrowser() {
	yieldPort.port.Call("postMessage", nil)
	<-yieldPort.wake
}
