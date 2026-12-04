// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveTenantRoleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveTenantRoleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveTenantRoleResponse
	GetStatusCode() *int32
	SetBody(v *RemoveTenantRoleResponseBody) *RemoveTenantRoleResponse
	GetBody() *RemoveTenantRoleResponseBody
}

type RemoveTenantRoleResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveTenantRoleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveTenantRoleResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveTenantRoleResponse) GoString() string {
	return s.String()
}

func (s *RemoveTenantRoleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveTenantRoleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveTenantRoleResponse) GetBody() *RemoveTenantRoleResponseBody {
	return s.Body
}

func (s *RemoveTenantRoleResponse) SetHeaders(v map[string]*string) *RemoveTenantRoleResponse {
	s.Headers = v
	return s
}

func (s *RemoveTenantRoleResponse) SetStatusCode(v int32) *RemoveTenantRoleResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveTenantRoleResponse) SetBody(v *RemoveTenantRoleResponseBody) *RemoveTenantRoleResponse {
	s.Body = v
	return s
}

func (s *RemoveTenantRoleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
