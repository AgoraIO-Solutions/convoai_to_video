package main

import "testing"

func TestDefaultColorSpaceDeclaresBT601Limited(t *testing.T) {
	// Two things matter, in this order. Matrix 0 is GBR -- the Go zero value --
	// and the original green-face bug. Then the declared value must be the one
	// the pixel data has: BT.601 coefficients, limited range. The browser
	// measurement behind that is in colorspace.go; "unspecified" (2) is not a
	// safe middle ground, because the two decoder paths fill it in differently
	// and the picture changes colour when a renegotiation swaps them.
	cs := defaultColorSpace()
	if cs.MatrixId == 0 {
		t.Fatalf("matrix 0 means GBR, and on AV1 is not even conformant for 4:2:0: %+v", cs)
	}
	if cs.MatrixId != 6 {
		// 5 (BT.470BG) has the same coefficients but Chrome's macOS hardware decoder
		// does not apply it; 6 (SMPTE 170M) it does. Measured 2026-11-10.
		t.Fatalf("matrix %d: must be 6 (SMPTE 170M), the one label every decoder applies as BT.601: %+v", cs.MatrixId, cs)
	}
	if cs.RangeId != 1 {
		t.Fatalf("range %d: I420 from libyuv/ffmpeg defaults is limited range (1): %+v", cs.RangeId, cs)
	}
	if cs.PrimariesId != 6 || cs.TransferId != 6 {
		t.Fatalf("primaries/transfer should be SMPTE 170M (6), the set that was validated end to end: %+v", cs)
	}
}
