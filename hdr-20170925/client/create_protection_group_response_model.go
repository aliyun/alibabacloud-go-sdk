// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProtectionGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateProtectionGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateProtectionGroupResponse
	GetStatusCode() *int32
	SetBody(v *CreateProtectionGroupResponseBody) *CreateProtectionGroupResponse
	GetBody() *CreateProtectionGroupResponseBody
}

type CreateProtectionGroupResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateProtectionGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateProtectionGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateProtectionGroupResponse) GoString() string {
	return s.String()
}

func (s *CreateProtectionGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateProtectionGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateProtectionGroupResponse) GetBody() *CreateProtectionGroupResponseBody {
	return s.Body
}

func (s *CreateProtectionGroupResponse) SetHeaders(v map[string]*string) *CreateProtectionGroupResponse {
	s.Headers = v
	return s
}

func (s *CreateProtectionGroupResponse) SetStatusCode(v int32) *CreateProtectionGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateProtectionGroupResponse) SetBody(v *CreateProtectionGroupResponseBody) *CreateProtectionGroupResponse {
	s.Body = v
	return s
}

func (s *CreateProtectionGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
