// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationJobInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMvRecommendationJobInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMvRecommendationJobInfoResponse
	GetStatusCode() *int32
	SetBody(v *ListMvRecommendationJobInfoResponseBody) *ListMvRecommendationJobInfoResponse
	GetBody() *ListMvRecommendationJobInfoResponseBody
}

type ListMvRecommendationJobInfoResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMvRecommendationJobInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMvRecommendationJobInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationJobInfoResponse) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationJobInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMvRecommendationJobInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMvRecommendationJobInfoResponse) GetBody() *ListMvRecommendationJobInfoResponseBody {
	return s.Body
}

func (s *ListMvRecommendationJobInfoResponse) SetHeaders(v map[string]*string) *ListMvRecommendationJobInfoResponse {
	s.Headers = v
	return s
}

func (s *ListMvRecommendationJobInfoResponse) SetStatusCode(v int32) *ListMvRecommendationJobInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponse) SetBody(v *ListMvRecommendationJobInfoResponseBody) *ListMvRecommendationJobInfoResponse {
	s.Body = v
	return s
}

func (s *ListMvRecommendationJobInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
