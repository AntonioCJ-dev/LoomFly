//go:build !linux

package main

type padReader struct{}

var pads = &padReader{}

func (*padReader) listen() (chan string, func()) { return make(chan string), func() {} }
func (*padReader) names() []string               { return nil }
