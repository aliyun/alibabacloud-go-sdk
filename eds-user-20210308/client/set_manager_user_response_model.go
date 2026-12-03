// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetManagerUserResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetManagerUserResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetManagerUserResponse
	GetStatusCode() *int32
	SetBody(v *SetManagerUserResponseBody) *SetManagerUserResponse
	GetBody() *SetManagerUserResponseBody
}

type SetManagerUserResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetManagerUserResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetManagerUserResponse) String() string {
	return dara.Prettify(s)
}

func (s SetManagerUserResponse) GoString() string {
	return s.String()
}

func (s *SetManagerUserResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetManagerUserResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetManagerUserResponse) GetBody() *SetManagerUserResponseBody {
	return s.Body
}

func (s *SetManagerUserResponse) SetHeaders(v map[string]*string) *SetManagerUserResponse {
	s.Headers = v
	return s
}

func (s *SetManagerUserResponse) SetStatusCode(v int32) *SetManagerUserResponse {
	s.StatusCode = &v
	return s
}

func (s *SetManagerUserResponse) SetBody(v *SetManagerUserResponseBody) *SetManagerUserResponse {
	s.Body = v
	return s
}

func (s *SetManagerUserResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
