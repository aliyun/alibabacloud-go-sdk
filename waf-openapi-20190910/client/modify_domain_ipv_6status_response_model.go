// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDomainIpv6StatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyDomainIpv6StatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyDomainIpv6StatusResponse
	GetStatusCode() *int32
	SetBody(v *ModifyDomainIpv6StatusResponseBody) *ModifyDomainIpv6StatusResponse
	GetBody() *ModifyDomainIpv6StatusResponseBody
}

type ModifyDomainIpv6StatusResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyDomainIpv6StatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyDomainIpv6StatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyDomainIpv6StatusResponse) GoString() string {
	return s.String()
}

func (s *ModifyDomainIpv6StatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyDomainIpv6StatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyDomainIpv6StatusResponse) GetBody() *ModifyDomainIpv6StatusResponseBody {
	return s.Body
}

func (s *ModifyDomainIpv6StatusResponse) SetHeaders(v map[string]*string) *ModifyDomainIpv6StatusResponse {
	s.Headers = v
	return s
}

func (s *ModifyDomainIpv6StatusResponse) SetStatusCode(v int32) *ModifyDomainIpv6StatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyDomainIpv6StatusResponse) SetBody(v *ModifyDomainIpv6StatusResponseBody) *ModifyDomainIpv6StatusResponse {
	s.Body = v
	return s
}

func (s *ModifyDomainIpv6StatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
