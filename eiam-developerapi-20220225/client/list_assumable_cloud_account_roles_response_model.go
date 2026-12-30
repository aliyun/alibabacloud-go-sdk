// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssumableCloudAccountRolesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAssumableCloudAccountRolesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAssumableCloudAccountRolesResponse
	GetStatusCode() *int32
	SetBody(v *ListAssumableCloudAccountRolesResponseBody) *ListAssumableCloudAccountRolesResponse
	GetBody() *ListAssumableCloudAccountRolesResponseBody
}

type ListAssumableCloudAccountRolesResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAssumableCloudAccountRolesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAssumableCloudAccountRolesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAssumableCloudAccountRolesResponse) GoString() string {
	return s.String()
}

func (s *ListAssumableCloudAccountRolesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAssumableCloudAccountRolesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAssumableCloudAccountRolesResponse) GetBody() *ListAssumableCloudAccountRolesResponseBody {
	return s.Body
}

func (s *ListAssumableCloudAccountRolesResponse) SetHeaders(v map[string]*string) *ListAssumableCloudAccountRolesResponse {
	s.Headers = v
	return s
}

func (s *ListAssumableCloudAccountRolesResponse) SetStatusCode(v int32) *ListAssumableCloudAccountRolesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponse) SetBody(v *ListAssumableCloudAccountRolesResponseBody) *ListAssumableCloudAccountRolesResponse {
	s.Body = v
	return s
}

func (s *ListAssumableCloudAccountRolesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
