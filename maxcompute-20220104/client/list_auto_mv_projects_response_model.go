// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvProjectsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoMvProjectsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoMvProjectsResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoMvProjectsResponseBody) *ListAutoMvProjectsResponse
	GetBody() *ListAutoMvProjectsResponseBody
}

type ListAutoMvProjectsResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoMvProjectsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoMvProjectsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvProjectsResponse) GoString() string {
	return s.String()
}

func (s *ListAutoMvProjectsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoMvProjectsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoMvProjectsResponse) GetBody() *ListAutoMvProjectsResponseBody {
	return s.Body
}

func (s *ListAutoMvProjectsResponse) SetHeaders(v map[string]*string) *ListAutoMvProjectsResponse {
	s.Headers = v
	return s
}

func (s *ListAutoMvProjectsResponse) SetStatusCode(v int32) *ListAutoMvProjectsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoMvProjectsResponse) SetBody(v *ListAutoMvProjectsResponseBody) *ListAutoMvProjectsResponse {
	s.Body = v
	return s
}

func (s *ListAutoMvProjectsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
