// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantRolePolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTenantRolePolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTenantRolePolicyResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTenantRolePolicyResponseBody) *UpdateTenantRolePolicyResponse
	GetBody() *UpdateTenantRolePolicyResponseBody
}

type UpdateTenantRolePolicyResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTenantRolePolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTenantRolePolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantRolePolicyResponse) GoString() string {
	return s.String()
}

func (s *UpdateTenantRolePolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTenantRolePolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTenantRolePolicyResponse) GetBody() *UpdateTenantRolePolicyResponseBody {
	return s.Body
}

func (s *UpdateTenantRolePolicyResponse) SetHeaders(v map[string]*string) *UpdateTenantRolePolicyResponse {
	s.Headers = v
	return s
}

func (s *UpdateTenantRolePolicyResponse) SetStatusCode(v int32) *UpdateTenantRolePolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTenantRolePolicyResponse) SetBody(v *UpdateTenantRolePolicyResponseBody) *UpdateTenantRolePolicyResponse {
	s.Body = v
	return s
}

func (s *UpdateTenantRolePolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
