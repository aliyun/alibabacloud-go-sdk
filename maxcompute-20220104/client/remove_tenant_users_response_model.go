// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveTenantUsersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveTenantUsersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveTenantUsersResponse
	GetStatusCode() *int32
	SetBody(v *RemoveTenantUsersResponseBody) *RemoveTenantUsersResponse
	GetBody() *RemoveTenantUsersResponseBody
}

type RemoveTenantUsersResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveTenantUsersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveTenantUsersResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveTenantUsersResponse) GoString() string {
	return s.String()
}

func (s *RemoveTenantUsersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveTenantUsersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveTenantUsersResponse) GetBody() *RemoveTenantUsersResponseBody {
	return s.Body
}

func (s *RemoveTenantUsersResponse) SetHeaders(v map[string]*string) *RemoveTenantUsersResponse {
	s.Headers = v
	return s
}

func (s *RemoveTenantUsersResponse) SetStatusCode(v int32) *RemoveTenantUsersResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveTenantUsersResponse) SetBody(v *RemoveTenantUsersResponseBody) *RemoveTenantUsersResponse {
	s.Body = v
	return s
}

func (s *RemoveTenantUsersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
