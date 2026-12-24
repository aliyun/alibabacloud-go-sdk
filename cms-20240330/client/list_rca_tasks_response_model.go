// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRcaTasksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListRcaTasksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListRcaTasksResponse
	GetStatusCode() *int32
	SetBody(v *ListRcaTasksResponseBody) *ListRcaTasksResponse
	GetBody() *ListRcaTasksResponseBody
}

type ListRcaTasksResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListRcaTasksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListRcaTasksResponse) String() string {
	return dara.Prettify(s)
}

func (s ListRcaTasksResponse) GoString() string {
	return s.String()
}

func (s *ListRcaTasksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListRcaTasksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListRcaTasksResponse) GetBody() *ListRcaTasksResponseBody {
	return s.Body
}

func (s *ListRcaTasksResponse) SetHeaders(v map[string]*string) *ListRcaTasksResponse {
	s.Headers = v
	return s
}

func (s *ListRcaTasksResponse) SetStatusCode(v int32) *ListRcaTasksResponse {
	s.StatusCode = &v
	return s
}

func (s *ListRcaTasksResponse) SetBody(v *ListRcaTasksResponseBody) *ListRcaTasksResponse {
	s.Body = v
	return s
}

func (s *ListRcaTasksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
