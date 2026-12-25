// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddPoolEndpointServiceWhitelistUidsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddPoolEndpointServiceWhitelistUidsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddPoolEndpointServiceWhitelistUidsResponse
	GetStatusCode() *int32
	SetBody(v *AddPoolEndpointServiceWhitelistUidsResponseBody) *AddPoolEndpointServiceWhitelistUidsResponse
	GetBody() *AddPoolEndpointServiceWhitelistUidsResponseBody
}

type AddPoolEndpointServiceWhitelistUidsResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddPoolEndpointServiceWhitelistUidsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddPoolEndpointServiceWhitelistUidsResponse) String() string {
	return dara.Prettify(s)
}

func (s AddPoolEndpointServiceWhitelistUidsResponse) GoString() string {
	return s.String()
}

func (s *AddPoolEndpointServiceWhitelistUidsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddPoolEndpointServiceWhitelistUidsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddPoolEndpointServiceWhitelistUidsResponse) GetBody() *AddPoolEndpointServiceWhitelistUidsResponseBody {
	return s.Body
}

func (s *AddPoolEndpointServiceWhitelistUidsResponse) SetHeaders(v map[string]*string) *AddPoolEndpointServiceWhitelistUidsResponse {
	s.Headers = v
	return s
}

func (s *AddPoolEndpointServiceWhitelistUidsResponse) SetStatusCode(v int32) *AddPoolEndpointServiceWhitelistUidsResponse {
	s.StatusCode = &v
	return s
}

func (s *AddPoolEndpointServiceWhitelistUidsResponse) SetBody(v *AddPoolEndpointServiceWhitelistUidsResponseBody) *AddPoolEndpointServiceWhitelistUidsResponse {
	s.Body = v
	return s
}

func (s *AddPoolEndpointServiceWhitelistUidsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
