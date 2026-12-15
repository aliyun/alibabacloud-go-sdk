// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateFindingRecommendationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GenerateFindingRecommendationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GenerateFindingRecommendationResponse
	GetStatusCode() *int32
	SetBody(v *GenerateFindingRecommendationResponseBody) *GenerateFindingRecommendationResponse
	GetBody() *GenerateFindingRecommendationResponseBody
}

type GenerateFindingRecommendationResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GenerateFindingRecommendationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GenerateFindingRecommendationResponse) String() string {
	return dara.Prettify(s)
}

func (s GenerateFindingRecommendationResponse) GoString() string {
	return s.String()
}

func (s *GenerateFindingRecommendationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GenerateFindingRecommendationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GenerateFindingRecommendationResponse) GetBody() *GenerateFindingRecommendationResponseBody {
	return s.Body
}

func (s *GenerateFindingRecommendationResponse) SetHeaders(v map[string]*string) *GenerateFindingRecommendationResponse {
	s.Headers = v
	return s
}

func (s *GenerateFindingRecommendationResponse) SetStatusCode(v int32) *GenerateFindingRecommendationResponse {
	s.StatusCode = &v
	return s
}

func (s *GenerateFindingRecommendationResponse) SetBody(v *GenerateFindingRecommendationResponseBody) *GenerateFindingRecommendationResponse {
	s.Body = v
	return s
}

func (s *GenerateFindingRecommendationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
