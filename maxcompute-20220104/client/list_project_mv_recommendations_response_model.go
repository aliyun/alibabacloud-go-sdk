// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectMvRecommendationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListProjectMvRecommendationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListProjectMvRecommendationsResponse
	GetStatusCode() *int32
	SetBody(v *ListProjectMvRecommendationsResponseBody) *ListProjectMvRecommendationsResponse
	GetBody() *ListProjectMvRecommendationsResponseBody
}

type ListProjectMvRecommendationsResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListProjectMvRecommendationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListProjectMvRecommendationsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMvRecommendationsResponse) GoString() string {
	return s.String()
}

func (s *ListProjectMvRecommendationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListProjectMvRecommendationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListProjectMvRecommendationsResponse) GetBody() *ListProjectMvRecommendationsResponseBody {
	return s.Body
}

func (s *ListProjectMvRecommendationsResponse) SetHeaders(v map[string]*string) *ListProjectMvRecommendationsResponse {
	s.Headers = v
	return s
}

func (s *ListProjectMvRecommendationsResponse) SetStatusCode(v int32) *ListProjectMvRecommendationsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListProjectMvRecommendationsResponse) SetBody(v *ListProjectMvRecommendationsResponseBody) *ListProjectMvRecommendationsResponse {
	s.Body = v
	return s
}

func (s *ListProjectMvRecommendationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
