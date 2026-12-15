// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateFindingRecommendationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GenerateFindingRecommendationResponseBody
	GetRequestId() *string
}

type GenerateFindingRecommendationResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 6C1967B2-82F1-5C18-99AF-D887720EEA28
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GenerateFindingRecommendationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GenerateFindingRecommendationResponseBody) GoString() string {
	return s.String()
}

func (s *GenerateFindingRecommendationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GenerateFindingRecommendationResponseBody) SetRequestId(v string) *GenerateFindingRecommendationResponseBody {
	s.RequestId = &v
	return s
}

func (s *GenerateFindingRecommendationResponseBody) Validate() error {
	return dara.Validate(s)
}
