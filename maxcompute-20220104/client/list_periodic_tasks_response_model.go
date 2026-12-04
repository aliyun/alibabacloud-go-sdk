// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPeriodicTasksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListPeriodicTasksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListPeriodicTasksResponse
	GetStatusCode() *int32
	SetBody(v *ListPeriodicTasksResponseBody) *ListPeriodicTasksResponse
	GetBody() *ListPeriodicTasksResponseBody
}

type ListPeriodicTasksResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListPeriodicTasksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListPeriodicTasksResponse) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTasksResponse) GoString() string {
	return s.String()
}

func (s *ListPeriodicTasksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListPeriodicTasksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListPeriodicTasksResponse) GetBody() *ListPeriodicTasksResponseBody {
	return s.Body
}

func (s *ListPeriodicTasksResponse) SetHeaders(v map[string]*string) *ListPeriodicTasksResponse {
	s.Headers = v
	return s
}

func (s *ListPeriodicTasksResponse) SetStatusCode(v int32) *ListPeriodicTasksResponse {
	s.StatusCode = &v
	return s
}

func (s *ListPeriodicTasksResponse) SetBody(v *ListPeriodicTasksResponseBody) *ListPeriodicTasksResponse {
	s.Body = v
	return s
}

func (s *ListPeriodicTasksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
