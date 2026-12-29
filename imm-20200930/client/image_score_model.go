// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageScore interface {
	dara.Model
	String() string
	GoString() string
	SetOverallQualityScore(v float32) *ImageScore
	GetOverallQualityScore() *float32
}

type ImageScore struct {
	// The overall quality score of the image. This score is automatically evaluated by AI and is primarily based on subjective aesthetics. It is affected by multiple factors such as composition, brightness, contrast, color, and clarity. The value ranges from 0 to 1. A higher value indicates better quality.
	//
	// example:
	//
	// 0.736
	OverallQualityScore *float32 `json:"OverallQualityScore,omitempty" xml:"OverallQualityScore,omitempty"`
}

func (s ImageScore) String() string {
	return dara.Prettify(s)
}

func (s ImageScore) GoString() string {
	return s.String()
}

func (s *ImageScore) GetOverallQualityScore() *float32 {
	return s.OverallQualityScore
}

func (s *ImageScore) SetOverallQualityScore(v float32) *ImageScore {
	s.OverallQualityScore = &v
	return s
}

func (s *ImageScore) Validate() error {
	return dara.Validate(s)
}
