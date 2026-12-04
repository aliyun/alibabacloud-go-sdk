// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSimilarJobInfosResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSimilarJobInfosResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSimilarJobInfosResponse
	GetStatusCode() *int32
	SetBody(v *ListSimilarJobInfosResponseBody) *ListSimilarJobInfosResponse
	GetBody() *ListSimilarJobInfosResponseBody
}

type ListSimilarJobInfosResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSimilarJobInfosResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSimilarJobInfosResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSimilarJobInfosResponse) GoString() string {
	return s.String()
}

func (s *ListSimilarJobInfosResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSimilarJobInfosResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSimilarJobInfosResponse) GetBody() *ListSimilarJobInfosResponseBody {
	return s.Body
}

func (s *ListSimilarJobInfosResponse) SetHeaders(v map[string]*string) *ListSimilarJobInfosResponse {
	s.Headers = v
	return s
}

func (s *ListSimilarJobInfosResponse) SetStatusCode(v int32) *ListSimilarJobInfosResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSimilarJobInfosResponse) SetBody(v *ListSimilarJobInfosResponseBody) *ListSimilarJobInfosResponse {
	s.Body = v
	return s
}

func (s *ListSimilarJobInfosResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
