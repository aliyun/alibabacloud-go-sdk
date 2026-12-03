// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProtectionGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateProtectionGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateProtectionGroupResponse
	GetStatusCode() *int32
	SetBody(v *UpdateProtectionGroupResponseBody) *UpdateProtectionGroupResponse
	GetBody() *UpdateProtectionGroupResponseBody
}

type UpdateProtectionGroupResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateProtectionGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateProtectionGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateProtectionGroupResponse) GoString() string {
	return s.String()
}

func (s *UpdateProtectionGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateProtectionGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateProtectionGroupResponse) GetBody() *UpdateProtectionGroupResponseBody {
	return s.Body
}

func (s *UpdateProtectionGroupResponse) SetHeaders(v map[string]*string) *UpdateProtectionGroupResponse {
	s.Headers = v
	return s
}

func (s *UpdateProtectionGroupResponse) SetStatusCode(v int32) *UpdateProtectionGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateProtectionGroupResponse) SetBody(v *UpdateProtectionGroupResponseBody) *UpdateProtectionGroupResponse {
	s.Body = v
	return s
}

func (s *UpdateProtectionGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
