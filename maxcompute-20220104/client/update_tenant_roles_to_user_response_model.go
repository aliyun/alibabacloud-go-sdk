// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantRolesToUserResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTenantRolesToUserResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTenantRolesToUserResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTenantRolesToUserResponseBody) *UpdateTenantRolesToUserResponse
	GetBody() *UpdateTenantRolesToUserResponseBody
}

type UpdateTenantRolesToUserResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTenantRolesToUserResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTenantRolesToUserResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantRolesToUserResponse) GoString() string {
	return s.String()
}

func (s *UpdateTenantRolesToUserResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTenantRolesToUserResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTenantRolesToUserResponse) GetBody() *UpdateTenantRolesToUserResponseBody {
	return s.Body
}

func (s *UpdateTenantRolesToUserResponse) SetHeaders(v map[string]*string) *UpdateTenantRolesToUserResponse {
	s.Headers = v
	return s
}

func (s *UpdateTenantRolesToUserResponse) SetStatusCode(v int32) *UpdateTenantRolesToUserResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTenantRolesToUserResponse) SetBody(v *UpdateTenantRolesToUserResponseBody) *UpdateTenantRolesToUserResponse {
	s.Body = v
	return s
}

func (s *UpdateTenantRolesToUserResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
