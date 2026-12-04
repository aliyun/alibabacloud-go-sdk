// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTenantUsersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTenantUsersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTenantUsersResponse
	GetStatusCode() *int32
	SetBody(v *ListTenantUsersResponseBody) *ListTenantUsersResponse
	GetBody() *ListTenantUsersResponseBody
}

type ListTenantUsersResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTenantUsersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTenantUsersResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTenantUsersResponse) GoString() string {
	return s.String()
}

func (s *ListTenantUsersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTenantUsersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTenantUsersResponse) GetBody() *ListTenantUsersResponseBody {
	return s.Body
}

func (s *ListTenantUsersResponse) SetHeaders(v map[string]*string) *ListTenantUsersResponse {
	s.Headers = v
	return s
}

func (s *ListTenantUsersResponse) SetStatusCode(v int32) *ListTenantUsersResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTenantUsersResponse) SetBody(v *ListTenantUsersResponseBody) *ListTenantUsersResponse {
	s.Body = v
	return s
}

func (s *ListTenantUsersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
