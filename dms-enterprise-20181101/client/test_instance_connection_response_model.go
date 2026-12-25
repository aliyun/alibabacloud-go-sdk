// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestInstanceConnectionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TestInstanceConnectionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TestInstanceConnectionResponse
	GetStatusCode() *int32
	SetBody(v *TestInstanceConnectionResponseBody) *TestInstanceConnectionResponse
	GetBody() *TestInstanceConnectionResponseBody
}

type TestInstanceConnectionResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TestInstanceConnectionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TestInstanceConnectionResponse) String() string {
	return dara.Prettify(s)
}

func (s TestInstanceConnectionResponse) GoString() string {
	return s.String()
}

func (s *TestInstanceConnectionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TestInstanceConnectionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TestInstanceConnectionResponse) GetBody() *TestInstanceConnectionResponseBody {
	return s.Body
}

func (s *TestInstanceConnectionResponse) SetHeaders(v map[string]*string) *TestInstanceConnectionResponse {
	s.Headers = v
	return s
}

func (s *TestInstanceConnectionResponse) SetStatusCode(v int32) *TestInstanceConnectionResponse {
	s.StatusCode = &v
	return s
}

func (s *TestInstanceConnectionResponse) SetBody(v *TestInstanceConnectionResponseBody) *TestInstanceConnectionResponse {
	s.Body = v
	return s
}

func (s *TestInstanceConnectionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
