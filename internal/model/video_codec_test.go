package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInferVideoCodecAndReleaseGroup(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input        string
		codec        NullVideoCodec
		releaseGroup NullString
	}{
		{"Show.S01E01.1080p.WEB.h264-GRP", NewNullVideoCodec(VideoCodecH264), NewNullString("GRP")},
		{"Show.S01E01.1080p.WEB.H.264-GRP", NewNullVideoCodec(VideoCodecH264), NewNullString("GRP")},
		{"Show.S01E01.1080p.WEB.AVC-GRP", NewNullVideoCodec(VideoCodecH264), NewNullString("GRP")},
		{"Show.S01E01.1080p.x265-GRP", NewNullVideoCodec(VideoCodecX265), NewNullString("GRP")},
		{"Show.S01E01.1080p.WEB.H.265-GRP", NewNullVideoCodec(VideoCodecX265), NewNullString("GRP")},
		{"Show.S01E01.1080p.WEB.H265-GRP", NewNullVideoCodec(VideoCodecX265), NewNullString("GRP")},
		{"Show.S01E01.1080p.HEVC-GRP", NewNullVideoCodec(VideoCodecX265), NewNullString("GRP")},
		{"Show 1080p HEVC x265 10bit", NewNullVideoCodec(VideoCodecX265), NullString{}},
		{"Show.S01E01.2160p.WEB.AV1-GRP", NewNullVideoCodec(VideoCodecAV1), NewNullString("GRP")},
		{"Show.S01E01.1080p.WEB-GRP", NullVideoCodec{}, NullString{}},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			codec, releaseGroup := InferVideoCodecAndReleaseGroup(test.input)
			assert.Equal(t, test.codec, codec)
			assert.Equal(t, test.releaseGroup, releaseGroup)
		})
	}
}
