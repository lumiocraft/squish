//go:build windows

package main

import "github.com/lumiocraft/lumio-squish/internal/overlay"

func runOverlay(version string, opts options) error {
	return overlay.Run(version, overlay.Options{Scale: opts.Scale, Skin: opts.Skin})
}

func selftestOverlay() error { return overlay.SelfTest() }
