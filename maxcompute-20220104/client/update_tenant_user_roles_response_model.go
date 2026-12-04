// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantUserRolesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTenantUserRolesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTenantUserRolesResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTenantUserRolesResponseBody) *UpdateTenantUserRolesResponse
	GetBody() *UpdateTenantUserRolesResponseBody
}

type UpdateTenantUserRolesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTenantUserRolesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTenantUserRolesResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantUserRolesResponse) GoString() string {
	return s.String()
}

func (s *UpdateTenantUserRolesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTenantUserRolesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTenantUserRolesResponse) GetBody() *UpdateTenantUserRolesResponseBody {
	return s.Body
}

func (s *UpdateTenantUserRolesResponse) SetHeaders(v map[string]*string) *UpdateTenantUserRolesResponse {
	s.Headers = v
	return s
}

func (s *UpdateTenantUserRolesResponse) SetStatusCode(v int32) *UpdateTenantUserRolesResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTenantUserRolesResponse) SetBody(v *UpdateTenantUserRolesResponseBody) *UpdateTenantUserRolesResponse {
	s.Body = v
	return s
}

func (s *UpdateTenantUserRolesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
