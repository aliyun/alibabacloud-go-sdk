// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestFailoverResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TestFailoverResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TestFailoverResponse
	GetStatusCode() *int32
	SetBody(v *TestFailoverResponseBody) *TestFailoverResponse
	GetBody() *TestFailoverResponseBody
}

type TestFailoverResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TestFailoverResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TestFailoverResponse) String() string {
	return dara.Prettify(s)
}

func (s TestFailoverResponse) GoString() string {
	return s.String()
}

func (s *TestFailoverResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TestFailoverResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TestFailoverResponse) GetBody() *TestFailoverResponseBody {
	return s.Body
}

func (s *TestFailoverResponse) SetHeaders(v map[string]*string) *TestFailoverResponse {
	s.Headers = v
	return s
}

func (s *TestFailoverResponse) SetStatusCode(v int32) *TestFailoverResponse {
	s.StatusCode = &v
	return s
}

func (s *TestFailoverResponse) SetBody(v *TestFailoverResponseBody) *TestFailoverResponse {
	s.Body = v
	return s
}

func (s *TestFailoverResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
