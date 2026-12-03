// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestFirstAPIResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TestFirstAPIResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TestFirstAPIResponse
	GetStatusCode() *int32
	SetBody(v *TestFirstAPIResponseBody) *TestFirstAPIResponse
	GetBody() *TestFirstAPIResponseBody
}

type TestFirstAPIResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TestFirstAPIResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TestFirstAPIResponse) String() string {
	return dara.Prettify(s)
}

func (s TestFirstAPIResponse) GoString() string {
	return s.String()
}

func (s *TestFirstAPIResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TestFirstAPIResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TestFirstAPIResponse) GetBody() *TestFirstAPIResponseBody {
	return s.Body
}

func (s *TestFirstAPIResponse) SetHeaders(v map[string]*string) *TestFirstAPIResponse {
	s.Headers = v
	return s
}

func (s *TestFirstAPIResponse) SetStatusCode(v int32) *TestFirstAPIResponse {
	s.StatusCode = &v
	return s
}

func (s *TestFirstAPIResponse) SetBody(v *TestFirstAPIResponseBody) *TestFirstAPIResponse {
	s.Body = v
	return s
}

func (s *TestFirstAPIResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
