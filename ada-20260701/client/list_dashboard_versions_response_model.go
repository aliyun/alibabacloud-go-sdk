// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDashboardVersionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDashboardVersionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDashboardVersionsResponse
	GetStatusCode() *int32
	SetBody(v *ListDashboardVersionsResponseBody) *ListDashboardVersionsResponse
	GetBody() *ListDashboardVersionsResponseBody
}

type ListDashboardVersionsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDashboardVersionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDashboardVersionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDashboardVersionsResponse) GoString() string {
	return s.String()
}

func (s *ListDashboardVersionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDashboardVersionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDashboardVersionsResponse) GetBody() *ListDashboardVersionsResponseBody {
	return s.Body
}

func (s *ListDashboardVersionsResponse) SetHeaders(v map[string]*string) *ListDashboardVersionsResponse {
	s.Headers = v
	return s
}

func (s *ListDashboardVersionsResponse) SetStatusCode(v int32) *ListDashboardVersionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDashboardVersionsResponse) SetBody(v *ListDashboardVersionsResponseBody) *ListDashboardVersionsResponse {
	s.Body = v
	return s
}

func (s *ListDashboardVersionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
