// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanTasksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSessionScanTasksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSessionScanTasksResponse
	GetStatusCode() *int32
	SetBody(v *ListSessionScanTasksResponseBody) *ListSessionScanTasksResponse
	GetBody() *ListSessionScanTasksResponseBody
}

type ListSessionScanTasksResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSessionScanTasksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSessionScanTasksResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanTasksResponse) GoString() string {
	return s.String()
}

func (s *ListSessionScanTasksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSessionScanTasksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSessionScanTasksResponse) GetBody() *ListSessionScanTasksResponseBody {
	return s.Body
}

func (s *ListSessionScanTasksResponse) SetHeaders(v map[string]*string) *ListSessionScanTasksResponse {
	s.Headers = v
	return s
}

func (s *ListSessionScanTasksResponse) SetStatusCode(v int32) *ListSessionScanTasksResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSessionScanTasksResponse) SetBody(v *ListSessionScanTasksResponseBody) *ListSessionScanTasksResponse {
	s.Body = v
	return s
}

func (s *ListSessionScanTasksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
