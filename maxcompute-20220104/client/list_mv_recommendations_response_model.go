// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMvRecommendationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMvRecommendationsResponse
	GetStatusCode() *int32
	SetBody(v *ListMvRecommendationsResponseBody) *ListMvRecommendationsResponse
	GetBody() *ListMvRecommendationsResponseBody
}

type ListMvRecommendationsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMvRecommendationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMvRecommendationsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsResponse) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMvRecommendationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMvRecommendationsResponse) GetBody() *ListMvRecommendationsResponseBody {
	return s.Body
}

func (s *ListMvRecommendationsResponse) SetHeaders(v map[string]*string) *ListMvRecommendationsResponse {
	s.Headers = v
	return s
}

func (s *ListMvRecommendationsResponse) SetStatusCode(v int32) *ListMvRecommendationsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMvRecommendationsResponse) SetBody(v *ListMvRecommendationsResponseBody) *ListMvRecommendationsResponse {
	s.Body = v
	return s
}

func (s *ListMvRecommendationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
