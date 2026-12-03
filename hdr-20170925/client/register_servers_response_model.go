// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRegisterServersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RegisterServersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RegisterServersResponse
	GetStatusCode() *int32
	SetBody(v *RegisterServersResponseBody) *RegisterServersResponse
	GetBody() *RegisterServersResponseBody
}

type RegisterServersResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RegisterServersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RegisterServersResponse) String() string {
	return dara.Prettify(s)
}

func (s RegisterServersResponse) GoString() string {
	return s.String()
}

func (s *RegisterServersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RegisterServersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RegisterServersResponse) GetBody() *RegisterServersResponseBody {
	return s.Body
}

func (s *RegisterServersResponse) SetHeaders(v map[string]*string) *RegisterServersResponse {
	s.Headers = v
	return s
}

func (s *RegisterServersResponse) SetStatusCode(v int32) *RegisterServersResponse {
	s.StatusCode = &v
	return s
}

func (s *RegisterServersResponse) SetBody(v *RegisterServersResponseBody) *RegisterServersResponse {
	s.Body = v
	return s
}

func (s *RegisterServersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
