// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVideoInsight interface {
	dara.Model
	String() string
	GoString() string
	SetCaption(v string) *VideoInsight
	GetCaption() *string
	SetDescription(v string) *VideoInsight
	GetDescription() *string
	SetMultilingualContent(v map[string]*MultilingualContentEntry) *VideoInsight
	GetMultilingualContent() map[string]*MultilingualContentEntry
}

type VideoInsight struct {
	// The video synopsis.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// The video shows two different scenes: one features a stationary white plate, a black bottle, and a transparent glass, and the other shows a hand holding a shampoo bottle labeled "YEZOLU" moving slowly upward in a bathroom
	Caption *string `json:"Caption,omitempty" xml:"Caption,omitempty"`
	// The detailed description of the video content.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// The scene shows a slightly chubby orange cat lying on a light gray fabric sofa with its body slightly curled up
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The multilingual video information content.
	MultilingualContent map[string]*MultilingualContentEntry `json:"MultilingualContent,omitempty" xml:"MultilingualContent,omitempty"`
}

func (s VideoInsight) String() string {
	return dara.Prettify(s)
}

func (s VideoInsight) GoString() string {
	return s.String()
}

func (s *VideoInsight) GetCaption() *string {
	return s.Caption
}

func (s *VideoInsight) GetDescription() *string {
	return s.Description
}

func (s *VideoInsight) GetMultilingualContent() map[string]*MultilingualContentEntry {
	return s.MultilingualContent
}

func (s *VideoInsight) SetCaption(v string) *VideoInsight {
	s.Caption = &v
	return s
}

func (s *VideoInsight) SetDescription(v string) *VideoInsight {
	s.Description = &v
	return s
}

func (s *VideoInsight) SetMultilingualContent(v map[string]*MultilingualContentEntry) *VideoInsight {
	s.MultilingualContent = v
	return s
}

func (s *VideoInsight) Validate() error {
	return dara.Validate(s)
}
