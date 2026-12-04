// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMvRecommendationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMvRecommendationResponse
	GetStatusCode() *int32
	SetBody(v *GetMvRecommendationResponseBody) *GetMvRecommendationResponse
	GetBody() *GetMvRecommendationResponseBody
}

type GetMvRecommendationResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMvRecommendationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMvRecommendationResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationResponse) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMvRecommendationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMvRecommendationResponse) GetBody() *GetMvRecommendationResponseBody {
	return s.Body
}

func (s *GetMvRecommendationResponse) SetHeaders(v map[string]*string) *GetMvRecommendationResponse {
	s.Headers = v
	return s
}

func (s *GetMvRecommendationResponse) SetStatusCode(v int32) *GetMvRecommendationResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMvRecommendationResponse) SetBody(v *GetMvRecommendationResponseBody) *GetMvRecommendationResponse {
	s.Body = v
	return s
}

func (s *GetMvRecommendationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
