// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckRamRoleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckRamRoleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckRamRoleResponse
	GetStatusCode() *int32
	SetBody(v *CheckRamRoleResponseBody) *CheckRamRoleResponse
	GetBody() *CheckRamRoleResponseBody
}

type CheckRamRoleResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckRamRoleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckRamRoleResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckRamRoleResponse) GoString() string {
	return s.String()
}

func (s *CheckRamRoleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckRamRoleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckRamRoleResponse) GetBody() *CheckRamRoleResponseBody {
	return s.Body
}

func (s *CheckRamRoleResponse) SetHeaders(v map[string]*string) *CheckRamRoleResponse {
	s.Headers = v
	return s
}

func (s *CheckRamRoleResponse) SetStatusCode(v int32) *CheckRamRoleResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckRamRoleResponse) SetBody(v *CheckRamRoleResponseBody) *CheckRamRoleResponse {
	s.Body = v
	return s
}

func (s *CheckRamRoleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
