// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSecurityGroupMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSecurityGroupMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSecurityGroupMappingResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSecurityGroupMappingResponseBody) *UpdateSecurityGroupMappingResponse
	GetBody() *UpdateSecurityGroupMappingResponseBody
}

type UpdateSecurityGroupMappingResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSecurityGroupMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSecurityGroupMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSecurityGroupMappingResponse) GoString() string {
	return s.String()
}

func (s *UpdateSecurityGroupMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSecurityGroupMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSecurityGroupMappingResponse) GetBody() *UpdateSecurityGroupMappingResponseBody {
	return s.Body
}

func (s *UpdateSecurityGroupMappingResponse) SetHeaders(v map[string]*string) *UpdateSecurityGroupMappingResponse {
	s.Headers = v
	return s
}

func (s *UpdateSecurityGroupMappingResponse) SetStatusCode(v int32) *UpdateSecurityGroupMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSecurityGroupMappingResponse) SetBody(v *UpdateSecurityGroupMappingResponseBody) *UpdateSecurityGroupMappingResponse {
	s.Body = v
	return s
}

func (s *UpdateSecurityGroupMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
