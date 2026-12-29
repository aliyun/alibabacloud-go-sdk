// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTargetSubtitle interface {
	dara.Model
	String() string
	GoString() string
	SetDisableSubtitle(v bool) *TargetSubtitle
	GetDisableSubtitle() *bool
	SetExtractSubtitle(v *TargetSubtitleExtractSubtitle) *TargetSubtitle
	GetExtractSubtitle() *TargetSubtitleExtractSubtitle
	SetStream(v []*int32) *TargetSubtitle
	GetStream() []*int32
}

type TargetSubtitle struct {
	// Specifies whether to disable subtitle processing. Valid values:
	//
	// - true: Disables subtitle processing. Subtitles will not be included in the output file.
	//
	// - false: Does not disable subtitle processing. Default value.
	//
	// > When the API operation is GenerateVideoPlaylist and subtitles are generated, this field is required and must be set to false.
	//
	// example:
	//
	// false
	DisableSubtitle *bool `json:"DisableSubtitle,omitempty" xml:"DisableSubtitle,omitempty"`
	// The subtitle extraction configuration.
	//
	// > When the API operation is GenerateVideoPlaylist, this field is not supported.
	ExtractSubtitle *TargetSubtitleExtractSubtitle `json:"ExtractSubtitle,omitempty" xml:"ExtractSubtitle,omitempty" type:"Struct"`
	// The list of subtitle stream index numbers in the source file to be processed. An empty value (default) or an index number greater than 100 indicates that all subtitle streams are processed.
	//
	// - Example: `[0,1]` processes the subtitle streams with index numbers 0 and 1; `[1]` processes the subtitle stream with index number 1; `[101]` processes all subtitle streams.
	//
	// > Only subtitle streams with existing index numbers are processed. If a subtitle stream corresponding to an index number does not exist, the index number is ignored.
	Stream []*int32 `json:"Stream,omitempty" xml:"Stream,omitempty" type:"Repeated"`
}

func (s TargetSubtitle) String() string {
	return dara.Prettify(s)
}

func (s TargetSubtitle) GoString() string {
	return s.String()
}

func (s *TargetSubtitle) GetDisableSubtitle() *bool {
	return s.DisableSubtitle
}

func (s *TargetSubtitle) GetExtractSubtitle() *TargetSubtitleExtractSubtitle {
	return s.ExtractSubtitle
}

func (s *TargetSubtitle) GetStream() []*int32 {
	return s.Stream
}

func (s *TargetSubtitle) SetDisableSubtitle(v bool) *TargetSubtitle {
	s.DisableSubtitle = &v
	return s
}

func (s *TargetSubtitle) SetExtractSubtitle(v *TargetSubtitleExtractSubtitle) *TargetSubtitle {
	s.ExtractSubtitle = v
	return s
}

func (s *TargetSubtitle) SetStream(v []*int32) *TargetSubtitle {
	s.Stream = v
	return s
}

func (s *TargetSubtitle) Validate() error {
	if s.ExtractSubtitle != nil {
		if err := s.ExtractSubtitle.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TargetSubtitleExtractSubtitle struct {
	// The output format for subtitle extraction. Valid values:
	//
	// - ass
	//
	// - srt
	//
	// - webvtt
	//
	// example:
	//
	// webvtt
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// The OSS URL prefix for saving extracted subtitles.
	//
	// The URL format is oss://bucket/object, where bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the full path of the file including the file name extension.
	//
	// - Example: If the URI is oss://examplebucket/outputSubtitle, multiple OSS files with URLs in the format of oss://examplebucket/outputSubtitle_${index}.${ext} are generated, where ${ext} is the file name extension of the subtitle file, and ${index} is the 0-based sequence number of the generated subtitle file corresponding to the subtitle stream of the source video.
	//
	// example:
	//
	// oss://test-bucket/extractsubtitle
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s TargetSubtitleExtractSubtitle) String() string {
	return dara.Prettify(s)
}

func (s TargetSubtitleExtractSubtitle) GoString() string {
	return s.String()
}

func (s *TargetSubtitleExtractSubtitle) GetFormat() *string {
	return s.Format
}

func (s *TargetSubtitleExtractSubtitle) GetURI() *string {
	return s.URI
}

func (s *TargetSubtitleExtractSubtitle) SetFormat(v string) *TargetSubtitleExtractSubtitle {
	s.Format = &v
	return s
}

func (s *TargetSubtitleExtractSubtitle) SetURI(v string) *TargetSubtitleExtractSubtitle {
	s.URI = &v
	return s
}

func (s *TargetSubtitleExtractSubtitle) Validate() error {
	return dara.Validate(s)
}
