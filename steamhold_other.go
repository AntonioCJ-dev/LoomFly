//go:build !windows

package main

import "time"

func canHoldSteam(string) bool { return false }

func holdSteam(_, _ string, _ time.Duration) (func(), bool) { return nil, false }
