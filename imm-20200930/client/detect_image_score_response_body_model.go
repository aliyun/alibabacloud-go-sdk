// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetectImageScoreResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetImageScore(v *DetectImageScoreResponseBodyImageScore) *DetectImageScoreResponseBody
	GetImageScore() *DetectImageScoreResponseBodyImageScore
	SetRequestId(v string) *DetectImageScoreResponseBody
	GetRequestId() *string
}

type DetectImageScoreResponseBody struct {
	// The image score.
	ImageScore *DetectImageScoreResponseBodyImageScore `json:"ImageScore,omitempty" xml:"ImageScore,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 6E93D6C9-5AC0-49F9-914D-E02678D3****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DetectImageScoreResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DetectImageScoreResponseBody) GoString() string {
	return s.String()
}

func (s *DetectImageScoreResponseBody) GetImageScore() *DetectImageScoreResponseBodyImageScore {
	return s.ImageScore
}

func (s *DetectImageScoreResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DetectImageScoreResponseBody) SetImageScore(v *DetectImageScoreResponseBodyImageScore) *DetectImageScoreResponseBody {
	s.ImageScore = v
	return s
}

func (s *DetectImageScoreResponseBody) SetRequestId(v string) *DetectImageScoreResponseBody {
	s.RequestId = &v
	return s
}

func (s *DetectImageScoreResponseBody) Validate() error {
	if s.ImageScore != nil {
		if err := s.ImageScore.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DetectImageScoreResponseBodyImageScore struct {
	// The overall visual quality score of the image.
	//
	// example:
	//
	// 0.6
	OverallQualityScore *float32 `json:"OverallQualityScore,omitempty" xml:"OverallQualityScore,omitempty"`
}

func (s DetectImageScoreResponseBodyImageScore) String() string {
	return dara.Prettify(s)
}

func (s DetectImageScoreResponseBodyImageScore) GoString() string {
	return s.String()
}

func (s *DetectImageScoreResponseBodyImageScore) GetOverallQualityScore() *float32 {
	return s.OverallQualityScore
}

func (s *DetectImageScoreResponseBodyImageScore) SetOverallQualityScore(v float32) *DetectImageScoreResponseBodyImageScore {
	s.OverallQualityScore = &v
	return s
}

func (s *DetectImageScoreResponseBodyImageScore) Validate() error {
	return dara.Validate(s)
}
