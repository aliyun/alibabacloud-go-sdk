// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectDrProgressResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListProjectDrProgressResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListProjectDrProgressResponse
	GetStatusCode() *int32
	SetBody(v *ListProjectDrProgressResponseBody) *ListProjectDrProgressResponse
	GetBody() *ListProjectDrProgressResponseBody
}

type ListProjectDrProgressResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListProjectDrProgressResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListProjectDrProgressResponse) String() string {
	return dara.Prettify(s)
}

func (s ListProjectDrProgressResponse) GoString() string {
	return s.String()
}

func (s *ListProjectDrProgressResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListProjectDrProgressResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListProjectDrProgressResponse) GetBody() *ListProjectDrProgressResponseBody {
	return s.Body
}

func (s *ListProjectDrProgressResponse) SetHeaders(v map[string]*string) *ListProjectDrProgressResponse {
	s.Headers = v
	return s
}

func (s *ListProjectDrProgressResponse) SetStatusCode(v int32) *ListProjectDrProgressResponse {
	s.StatusCode = &v
	return s
}

func (s *ListProjectDrProgressResponse) SetBody(v *ListProjectDrProgressResponseBody) *ListProjectDrProgressResponse {
	s.Body = v
	return s
}

func (s *ListProjectDrProgressResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
