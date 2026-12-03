// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSecurityGroupMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSecurityGroupMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSecurityGroupMappingResponse
	GetStatusCode() *int32
	SetBody(v *CreateSecurityGroupMappingResponseBody) *CreateSecurityGroupMappingResponse
	GetBody() *CreateSecurityGroupMappingResponseBody
}

type CreateSecurityGroupMappingResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSecurityGroupMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSecurityGroupMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSecurityGroupMappingResponse) GoString() string {
	return s.String()
}

func (s *CreateSecurityGroupMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSecurityGroupMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSecurityGroupMappingResponse) GetBody() *CreateSecurityGroupMappingResponseBody {
	return s.Body
}

func (s *CreateSecurityGroupMappingResponse) SetHeaders(v map[string]*string) *CreateSecurityGroupMappingResponse {
	s.Headers = v
	return s
}

func (s *CreateSecurityGroupMappingResponse) SetStatusCode(v int32) *CreateSecurityGroupMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSecurityGroupMappingResponse) SetBody(v *CreateSecurityGroupMappingResponseBody) *CreateSecurityGroupMappingResponse {
	s.Body = v
	return s
}

func (s *CreateSecurityGroupMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
