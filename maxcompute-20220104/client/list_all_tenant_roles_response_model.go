// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAllTenantRolesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAllTenantRolesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAllTenantRolesResponse
	GetStatusCode() *int32
	SetBody(v *ListAllTenantRolesResponseBody) *ListAllTenantRolesResponse
	GetBody() *ListAllTenantRolesResponseBody
}

type ListAllTenantRolesResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAllTenantRolesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAllTenantRolesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponse) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAllTenantRolesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAllTenantRolesResponse) GetBody() *ListAllTenantRolesResponseBody {
	return s.Body
}

func (s *ListAllTenantRolesResponse) SetHeaders(v map[string]*string) *ListAllTenantRolesResponse {
	s.Headers = v
	return s
}

func (s *ListAllTenantRolesResponse) SetStatusCode(v int32) *ListAllTenantRolesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAllTenantRolesResponse) SetBody(v *ListAllTenantRolesResponseBody) *ListAllTenantRolesResponse {
	s.Body = v
	return s
}

func (s *ListAllTenantRolesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
