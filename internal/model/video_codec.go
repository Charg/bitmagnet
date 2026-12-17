package model

import (
	"regexp"
	"strings"

	"github.com/bitmagnet-io/bitmagnet/internal/keywords"
	"github.com/bitmagnet-io/bitmagnet/internal/regex"
	"github.com/hedhyw/rex/pkg/rex"
)

// VideoCodec represents the codec of a video
// ENUM(AV1, H264, x264, x265, XviD, DivX, MPEG2, MPEG4)
type VideoCodec string

func (v VideoCodec) Label() string {
	return v.String()
}

// videoCodecAliases maps other names for a codec, lowercased and without dots, to the codec.
var videoCodecAliases = map[string]VideoCodec{
	"avc":  VideoCodecH264,
	"hevc": VideoCodecX265,
	"h265": VideoCodecX265,
}

// videoCodecDottedKeywords match the dotted spellings of codec names, as in H.264 and H.265.
var videoCodecDottedKeywords = []string{"h\\.264", "h\\.265"}

func createVideoCodecAndOptionalReleaseGroupRegex() *regexp.Regexp {
	names := namesToLower(VideoCodecNames()...)
	for videoCodec := range videoCodecAliases {
		names = append(names, videoCodec)
	}

	names = append(names, videoCodecDottedKeywords...)

	return rex.New(
		rex.Group.Composite(
			rex.Chars.Begin(),
			regex.AnyNonWordChar().Repeat().OneOrMore(),
		).NonCaptured(),
		rex.Group.Composite(
			keywords.MustNewRexTokensFromKeywords(names...)...,
		),
		rex.Group.Composite(
			rex.Chars.End(),
			rex.Group.NonCaptured(
				rex.Chars.Single('-'),
				rex.Group.Define(regex.AnyWordChar().Repeat().OneOrMore()),
			),
			rex.Common.NotClass(regex.AnyNonWordChar()).Repeat().OneOrMore(),
		).NonCaptured(),
	).MustCompile()
}

var videoCodecAndOptionalReleaseGroupRegex = createVideoCodecAndOptionalReleaseGroupRegex()

func InferVideoCodecAndReleaseGroup(input string) (NullVideoCodec, NullString) {
	if match := videoCodecAndOptionalReleaseGroupRegex.FindStringSubmatch(input); match != nil {
		releaseGroup := NullString{
			String: match[2],
			Valid:  match[2] != "",
		}
		name := strings.ReplaceAll(match[1], ".", "")

		if videoCodec, parseErr := ParseVideoCodec(name); parseErr == nil {
			return NewNullVideoCodec(videoCodec), releaseGroup
		}

		if aliased, ok := videoCodecAliases[strings.ToLower(name)]; ok {
			return NewNullVideoCodec(aliased), releaseGroup
		}
	}

	return NullVideoCodec{}, NullString{}
}
