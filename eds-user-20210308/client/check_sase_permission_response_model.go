// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckSasePermissionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckSasePermissionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckSasePermissionResponse
	GetStatusCode() *int32
	SetBody(v *CheckSasePermissionResponseBody) *CheckSasePermissionResponse
	GetBody() *CheckSasePermissionResponseBody
}

type CheckSasePermissionResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckSasePermissionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckSasePermissionResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckSasePermissionResponse) GoString() string {
	return s.String()
}

func (s *CheckSasePermissionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckSasePermissionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckSasePermissionResponse) GetBody() *CheckSasePermissionResponseBody {
	return s.Body
}

func (s *CheckSasePermissionResponse) SetHeaders(v map[string]*string) *CheckSasePermissionResponse {
	s.Headers = v
	return s
}

func (s *CheckSasePermissionResponse) SetStatusCode(v int32) *CheckSasePermissionResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckSasePermissionResponse) SetBody(v *CheckSasePermissionResponseBody) *CheckSasePermissionResponse {
	s.Body = v
	return s
}

func (s *CheckSasePermissionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
