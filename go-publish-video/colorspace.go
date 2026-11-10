package main

import (
	agoraservice "github.com/AgoraIO-Extensions/Agora-Golang-Server-SDK/v2/go_sdk/rtc"
)

// Colour space sent with every video frame.
//
// It has to be set explicitly. `ExternalVideoFrame.ColorSpace` is a struct, so
// leaving it out does not mean "unspecified" -- Go zero-values it and the SDK
// copies all four fields to the native frame unconditionally. Its own source
// says so:
//
//	// fill color space: for go,the default value of struct 's member is zero value!
//	cFrame.color_space.matrix_id = C.int(frame.ColorSpace.MatrixId)
//
// These are H.273 indices, and in H.273 Table 4 the matrix index **0 is GBR**,
// not "unspecified" (which is 2). So an unset ColorSpace tells every receiver
// that the three I420 planes are Green, Blue and Red.
//
// # Why the default names BT.601 limited rather than "unspecified"
//
// An earlier version of this file declared 2 ("unspecified") for everything,
// on the argument that this process is handed raw I420 and should not guess.
// That was the wrong lesson, and the correction was measured rather than
// reasoned about, in Chrome 150 with a hardware H264 decoder available. With
// nothing declared, the browser's two decoder paths guess differently: the
// hardware path renders untagged I420 as BT.601 limited and ignores colour
// tags entirely; the software path renders untagged I420 as BT.709 limited and
// follows tags. A mute/unmute renegotiation rebuilds the decoder, and when the
// rebuild lands on the other path the skin and lipstick change colour mid-call.
// "Unspecified" does not avoid the guess; it hands it to two receivers that
// guess differently.
//
// Declaring what the pixels actually are ends that. I420 produced from RGB by
// libyuv or ffmpeg with default coefficients -- which is what this publisher's
// own test data is, and what most RGB-to-I420 conversions produce at any
// resolution -- is BT.601 limited range. Declared as such, the tag-following
// path renders exactly what the tag-ignoring path already rendered, and the
// decoder rebuild changes nothing visible. The same measurement showed the two
// alternatives failing: declaring BT.709 moved nothing (the data is not 709,
// and the one path that reads the tag already assumed it), and declaring full
// range darkened the whole picture on the path that believed it while the
// other path ignored it, so the mismatch got larger.
//
// The tuple below is (primaries 6, transfer 6, matrix 6, range 1): SMPTE 170M,
// which is BT.601 limited. Matrix 5 (BT.470BG) carries the same coefficients and
// is what the Go SDK's README suggests for AV1, but it is not enough: Chrome on
// macOS, measured 2026-11-10, renders a matrix-5 stream as BT.709 on the
// VideoToolbox hardware decoder while its software decoder honours the tag, so
// the mute/unmute decoder rebuild still changed the picture. With matrix 6 the
// same hardware decoder rendered BT.601 and the rebuild changed nothing. Use 6.
//
// # When to override it
//
// If your frames are genuinely something else -- Y'CbCr you converted yourself
// with BT.709 coefficients, or full-range data -- declare that instead, with
// the flags or the AVATAR_COLOR_* environment variables. The rule is that the
// declaration must match the data, not the resolution: a 1080p frame converted
// with libyuv defaults is still BT.601 limited. Declaring a matrix the data
// does not have is the one way this code makes a picture worse.
//
// # On the AV1 recommendation in the Go SDK README
//
// That README ("How to Encode with AV1 and Remain Compatible with Web
// Decoding") asks for (PrimariesId 2, TransferId 2, MatrixId 5, RangeId 1).
// This file declares BT.601 limited for every codec too, with matrix 6 rather
// than 5 for the macOS reason above, so there is nothing to branch on. For AV1
// a real matrix is also the conformant choice: the AV1 spec requires 4:4:4 when
// matrix_coefficients is MC_IDENTITY (0), and this publisher sends I420 (4:2:0),
// so the zero value is not merely wrong there but non-conformant.
var videoColorSpace = defaultColorSpace()

// defaultColorSpace is the colour space to publish when the caller has not
// named one: SMPTE 170M, i.e. BT.601 limited range. See the comment above for
// the measurement behind it, and why it is the same for H264, VP8 and AV1.
func defaultColorSpace() agoraservice.ColorSpaceType {
	return agoraservice.ColorSpaceType{
		RangeId:     1, // limited (broadcast) range
		MatrixId:    6, // SMPTE 170M = BT.601 coefficients -- NOT 0 (GBR), and not 5: macOS hardware ignores 5
		PrimariesId: 6, // SMPTE 170M
		TransferId:  6, // SMPTE 170M
	}
}
