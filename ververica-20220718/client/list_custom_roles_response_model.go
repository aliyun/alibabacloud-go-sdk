// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomRolesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCustomRolesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCustomRolesResponse
	GetStatusCode() *int32
	SetBody(v *ListCustomRolesResponseBody) *ListCustomRolesResponse
	GetBody() *ListCustomRolesResponseBody
}

type ListCustomRolesResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCustomRolesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCustomRolesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCustomRolesResponse) GoString() string {
	return s.String()
}

func (s *ListCustomRolesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCustomRolesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCustomRolesResponse) GetBody() *ListCustomRolesResponseBody {
	return s.Body
}

func (s *ListCustomRolesResponse) SetHeaders(v map[string]*string) *ListCustomRolesResponse {
	s.Headers = v
	return s
}

func (s *ListCustomRolesResponse) SetStatusCode(v int32) *ListCustomRolesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCustomRolesResponse) SetBody(v *ListCustomRolesResponseBody) *ListCustomRolesResponse {
	s.Body = v
	return s
}

func (s *ListCustomRolesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
