// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanExecutionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSessionScanExecutionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSessionScanExecutionsResponse
	GetStatusCode() *int32
	SetBody(v *ListSessionScanExecutionsResponseBody) *ListSessionScanExecutionsResponse
	GetBody() *ListSessionScanExecutionsResponseBody
}

type ListSessionScanExecutionsResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSessionScanExecutionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSessionScanExecutionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanExecutionsResponse) GoString() string {
	return s.String()
}

func (s *ListSessionScanExecutionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSessionScanExecutionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSessionScanExecutionsResponse) GetBody() *ListSessionScanExecutionsResponseBody {
	return s.Body
}

func (s *ListSessionScanExecutionsResponse) SetHeaders(v map[string]*string) *ListSessionScanExecutionsResponse {
	s.Headers = v
	return s
}

func (s *ListSessionScanExecutionsResponse) SetStatusCode(v int32) *ListSessionScanExecutionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSessionScanExecutionsResponse) SetBody(v *ListSessionScanExecutionsResponseBody) *ListSessionScanExecutionsResponse {
	s.Body = v
	return s
}

func (s *ListSessionScanExecutionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
