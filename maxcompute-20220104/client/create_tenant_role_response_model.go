// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTenantRoleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateTenantRoleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateTenantRoleResponse
	GetStatusCode() *int32
	SetBody(v *CreateTenantRoleResponseBody) *CreateTenantRoleResponse
	GetBody() *CreateTenantRoleResponseBody
}

type CreateTenantRoleResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateTenantRoleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateTenantRoleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateTenantRoleResponse) GoString() string {
	return s.String()
}

func (s *CreateTenantRoleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateTenantRoleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateTenantRoleResponse) GetBody() *CreateTenantRoleResponseBody {
	return s.Body
}

func (s *CreateTenantRoleResponse) SetHeaders(v map[string]*string) *CreateTenantRoleResponse {
	s.Headers = v
	return s
}

func (s *CreateTenantRoleResponse) SetStatusCode(v int32) *CreateTenantRoleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateTenantRoleResponse) SetBody(v *CreateTenantRoleResponseBody) *CreateTenantRoleResponse {
	s.Body = v
	return s
}

func (s *CreateTenantRoleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
