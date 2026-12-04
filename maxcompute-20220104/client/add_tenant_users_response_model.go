// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddTenantUsersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddTenantUsersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddTenantUsersResponse
	GetStatusCode() *int32
	SetBody(v *AddTenantUsersResponseBody) *AddTenantUsersResponse
	GetBody() *AddTenantUsersResponseBody
}

type AddTenantUsersResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddTenantUsersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddTenantUsersResponse) String() string {
	return dara.Prettify(s)
}

func (s AddTenantUsersResponse) GoString() string {
	return s.String()
}

func (s *AddTenantUsersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddTenantUsersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddTenantUsersResponse) GetBody() *AddTenantUsersResponseBody {
	return s.Body
}

func (s *AddTenantUsersResponse) SetHeaders(v map[string]*string) *AddTenantUsersResponse {
	s.Headers = v
	return s
}

func (s *AddTenantUsersResponse) SetStatusCode(v int32) *AddTenantUsersResponse {
	s.StatusCode = &v
	return s
}

func (s *AddTenantUsersResponse) SetBody(v *AddTenantUsersResponseBody) *AddTenantUsersResponse {
	s.Body = v
	return s
}

func (s *AddTenantUsersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
