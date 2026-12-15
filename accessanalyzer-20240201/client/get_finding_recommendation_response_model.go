// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingRecommendationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFindingRecommendationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFindingRecommendationResponse
	GetStatusCode() *int32
	SetBody(v *GetFindingRecommendationResponseBody) *GetFindingRecommendationResponse
	GetBody() *GetFindingRecommendationResponseBody
}

type GetFindingRecommendationResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFindingRecommendationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFindingRecommendationResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFindingRecommendationResponse) GoString() string {
	return s.String()
}

func (s *GetFindingRecommendationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFindingRecommendationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFindingRecommendationResponse) GetBody() *GetFindingRecommendationResponseBody {
	return s.Body
}

func (s *GetFindingRecommendationResponse) SetHeaders(v map[string]*string) *GetFindingRecommendationResponse {
	s.Headers = v
	return s
}

func (s *GetFindingRecommendationResponse) SetStatusCode(v int32) *GetFindingRecommendationResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFindingRecommendationResponse) SetBody(v *GetFindingRecommendationResponseBody) *GetFindingRecommendationResponse {
	s.Body = v
	return s
}

func (s *GetFindingRecommendationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
