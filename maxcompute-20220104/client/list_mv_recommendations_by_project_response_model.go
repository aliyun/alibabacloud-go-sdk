// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationsByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMvRecommendationsByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMvRecommendationsByProjectResponse
	GetStatusCode() *int32
	SetBody(v *ListMvRecommendationsByProjectResponseBody) *ListMvRecommendationsByProjectResponse
	GetBody() *ListMvRecommendationsByProjectResponseBody
}

type ListMvRecommendationsByProjectResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMvRecommendationsByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMvRecommendationsByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsByProjectResponse) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMvRecommendationsByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMvRecommendationsByProjectResponse) GetBody() *ListMvRecommendationsByProjectResponseBody {
	return s.Body
}

func (s *ListMvRecommendationsByProjectResponse) SetHeaders(v map[string]*string) *ListMvRecommendationsByProjectResponse {
	s.Headers = v
	return s
}

func (s *ListMvRecommendationsByProjectResponse) SetStatusCode(v int32) *ListMvRecommendationsByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponse) SetBody(v *ListMvRecommendationsByProjectResponseBody) *ListMvRecommendationsByProjectResponse {
	s.Body = v
	return s
}

func (s *ListMvRecommendationsByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
