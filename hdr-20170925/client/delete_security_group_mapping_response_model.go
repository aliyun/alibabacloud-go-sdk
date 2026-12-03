// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSecurityGroupMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSecurityGroupMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSecurityGroupMappingResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSecurityGroupMappingResponseBody) *DeleteSecurityGroupMappingResponse
	GetBody() *DeleteSecurityGroupMappingResponseBody
}

type DeleteSecurityGroupMappingResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSecurityGroupMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSecurityGroupMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSecurityGroupMappingResponse) GoString() string {
	return s.String()
}

func (s *DeleteSecurityGroupMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSecurityGroupMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSecurityGroupMappingResponse) GetBody() *DeleteSecurityGroupMappingResponseBody {
	return s.Body
}

func (s *DeleteSecurityGroupMappingResponse) SetHeaders(v map[string]*string) *DeleteSecurityGroupMappingResponse {
	s.Headers = v
	return s
}

func (s *DeleteSecurityGroupMappingResponse) SetStatusCode(v int32) *DeleteSecurityGroupMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSecurityGroupMappingResponse) SetBody(v *DeleteSecurityGroupMappingResponseBody) *DeleteSecurityGroupMappingResponse {
	s.Body = v
	return s
}

func (s *DeleteSecurityGroupMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
