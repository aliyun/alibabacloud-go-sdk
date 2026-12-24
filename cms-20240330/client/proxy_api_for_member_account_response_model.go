// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProxyApiForMemberAccountResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ProxyApiForMemberAccountResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ProxyApiForMemberAccountResponse
	GetStatusCode() *int32
	SetBody(v *ProxyApiForMemberAccountResponseBody) *ProxyApiForMemberAccountResponse
	GetBody() *ProxyApiForMemberAccountResponseBody
}

type ProxyApiForMemberAccountResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ProxyApiForMemberAccountResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ProxyApiForMemberAccountResponse) String() string {
	return dara.Prettify(s)
}

func (s ProxyApiForMemberAccountResponse) GoString() string {
	return s.String()
}

func (s *ProxyApiForMemberAccountResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ProxyApiForMemberAccountResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ProxyApiForMemberAccountResponse) GetBody() *ProxyApiForMemberAccountResponseBody {
	return s.Body
}

func (s *ProxyApiForMemberAccountResponse) SetHeaders(v map[string]*string) *ProxyApiForMemberAccountResponse {
	s.Headers = v
	return s
}

func (s *ProxyApiForMemberAccountResponse) SetStatusCode(v int32) *ProxyApiForMemberAccountResponse {
	s.StatusCode = &v
	return s
}

func (s *ProxyApiForMemberAccountResponse) SetBody(v *ProxyApiForMemberAccountResponseBody) *ProxyApiForMemberAccountResponse {
	s.Body = v
	return s
}

func (s *ProxyApiForMemberAccountResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
