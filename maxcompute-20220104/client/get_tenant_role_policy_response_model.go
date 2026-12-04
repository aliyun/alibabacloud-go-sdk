// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantRolePolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTenantRolePolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTenantRolePolicyResponse
	GetStatusCode() *int32
	SetBody(v *GetTenantRolePolicyResponseBody) *GetTenantRolePolicyResponse
	GetBody() *GetTenantRolePolicyResponseBody
}

type GetTenantRolePolicyResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTenantRolePolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTenantRolePolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTenantRolePolicyResponse) GoString() string {
	return s.String()
}

func (s *GetTenantRolePolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTenantRolePolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTenantRolePolicyResponse) GetBody() *GetTenantRolePolicyResponseBody {
	return s.Body
}

func (s *GetTenantRolePolicyResponse) SetHeaders(v map[string]*string) *GetTenantRolePolicyResponse {
	s.Headers = v
	return s
}

func (s *GetTenantRolePolicyResponse) SetStatusCode(v int32) *GetTenantRolePolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTenantRolePolicyResponse) SetBody(v *GetTenantRolePolicyResponseBody) *GetTenantRolePolicyResponse {
	s.Body = v
	return s
}

func (s *GetTenantRolePolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
