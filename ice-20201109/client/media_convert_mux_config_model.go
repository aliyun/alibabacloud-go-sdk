// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMediaConvertMuxConfig interface {
	dara.Model
	String() string
	GoString() string
	SetSegment(v *MediaConvertSegment) *MediaConvertMuxConfig
	GetSegment() *MediaConvertSegment
}

type MediaConvertMuxConfig struct {
	// The segment configuration field. For more information, see the Segment details.
	//
	// This parameter takes effect only when Container is set to m3u8, hls-fmp4, mpd, or cmaf.
	Segment *MediaConvertSegment `json:"Segment,omitempty" xml:"Segment,omitempty"`
}

func (s MediaConvertMuxConfig) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertMuxConfig) GoString() string {
	return s.String()
}

func (s *MediaConvertMuxConfig) GetSegment() *MediaConvertSegment {
	return s.Segment
}

func (s *MediaConvertMuxConfig) SetSegment(v *MediaConvertSegment) *MediaConvertMuxConfig {
	s.Segment = v
	return s
}

func (s *MediaConvertMuxConfig) Validate() error {
	if s.Segment != nil {
		if err := s.Segment.Validate(); err != nil {
			return err
		}
	}
	return nil
}
