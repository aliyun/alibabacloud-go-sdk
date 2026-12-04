// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationsUtilityResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMvRecommendationsUtilityResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMvRecommendationsUtilityResponse
	GetStatusCode() *int32
	SetBody(v *GetMvRecommendationsUtilityResponseBody) *GetMvRecommendationsUtilityResponse
	GetBody() *GetMvRecommendationsUtilityResponseBody
}

type GetMvRecommendationsUtilityResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMvRecommendationsUtilityResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMvRecommendationsUtilityResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationsUtilityResponse) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationsUtilityResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMvRecommendationsUtilityResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMvRecommendationsUtilityResponse) GetBody() *GetMvRecommendationsUtilityResponseBody {
	return s.Body
}

func (s *GetMvRecommendationsUtilityResponse) SetHeaders(v map[string]*string) *GetMvRecommendationsUtilityResponse {
	s.Headers = v
	return s
}

func (s *GetMvRecommendationsUtilityResponse) SetStatusCode(v int32) *GetMvRecommendationsUtilityResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponse) SetBody(v *GetMvRecommendationsUtilityResponseBody) *GetMvRecommendationsUtilityResponse {
	s.Body = v
	return s
}

func (s *GetMvRecommendationsUtilityResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
