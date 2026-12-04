// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantUserResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTenantUserResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTenantUserResponse
	GetStatusCode() *int32
	SetBody(v *GetTenantUserResponseBody) *GetTenantUserResponse
	GetBody() *GetTenantUserResponseBody
}

type GetTenantUserResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTenantUserResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTenantUserResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTenantUserResponse) GoString() string {
	return s.String()
}

func (s *GetTenantUserResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTenantUserResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTenantUserResponse) GetBody() *GetTenantUserResponseBody {
	return s.Body
}

func (s *GetTenantUserResponse) SetHeaders(v map[string]*string) *GetTenantUserResponse {
	s.Headers = v
	return s
}

func (s *GetTenantUserResponse) SetStatusCode(v int32) *GetTenantUserResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTenantUserResponse) SetBody(v *GetTenantUserResponseBody) *GetTenantUserResponse {
	s.Body = v
	return s
}

func (s *GetTenantUserResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
