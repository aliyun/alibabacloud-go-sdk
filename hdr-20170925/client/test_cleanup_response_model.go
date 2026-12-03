// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestCleanupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TestCleanupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TestCleanupResponse
	GetStatusCode() *int32
	SetBody(v *TestCleanupResponseBody) *TestCleanupResponse
	GetBody() *TestCleanupResponseBody
}

type TestCleanupResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TestCleanupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TestCleanupResponse) String() string {
	return dara.Prettify(s)
}

func (s TestCleanupResponse) GoString() string {
	return s.String()
}

func (s *TestCleanupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TestCleanupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TestCleanupResponse) GetBody() *TestCleanupResponseBody {
	return s.Body
}

func (s *TestCleanupResponse) SetHeaders(v map[string]*string) *TestCleanupResponse {
	s.Headers = v
	return s
}

func (s *TestCleanupResponse) SetStatusCode(v int32) *TestCleanupResponse {
	s.StatusCode = &v
	return s
}

func (s *TestCleanupResponse) SetBody(v *TestCleanupResponseBody) *TestCleanupResponse {
	s.Body = v
	return s
}

func (s *TestCleanupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
