// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoopieThreadsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListLoopieThreadsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListLoopieThreadsResponse
	GetStatusCode() *int32
	SetBody(v *ListLoopieThreadsResponseBody) *ListLoopieThreadsResponse
	GetBody() *ListLoopieThreadsResponseBody
}

type ListLoopieThreadsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListLoopieThreadsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListLoopieThreadsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieThreadsResponse) GoString() string {
	return s.String()
}

func (s *ListLoopieThreadsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListLoopieThreadsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListLoopieThreadsResponse) GetBody() *ListLoopieThreadsResponseBody {
	return s.Body
}

func (s *ListLoopieThreadsResponse) SetHeaders(v map[string]*string) *ListLoopieThreadsResponse {
	s.Headers = v
	return s
}

func (s *ListLoopieThreadsResponse) SetStatusCode(v int32) *ListLoopieThreadsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListLoopieThreadsResponse) SetBody(v *ListLoopieThreadsResponseBody) *ListLoopieThreadsResponse {
	s.Body = v
	return s
}

func (s *ListLoopieThreadsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
