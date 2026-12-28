// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProxyApiForMemberAccountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *ProxyApiForMemberAccountRequest
	GetBody() *string
}

type ProxyApiForMemberAccountRequest struct {
	// The request parameters passed to the proxied API. The request body is a JSON object, and its fields depend on the API specified by proxyApi.
	//
	// example:
	//
	// {"MaxResults":10}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ProxyApiForMemberAccountRequest) String() string {
	return dara.Prettify(s)
}

func (s ProxyApiForMemberAccountRequest) GoString() string {
	return s.String()
}

func (s *ProxyApiForMemberAccountRequest) GetBody() *string {
	return s.Body
}

func (s *ProxyApiForMemberAccountRequest) SetBody(v string) *ProxyApiForMemberAccountRequest {
	s.Body = &v
	return s
}

func (s *ProxyApiForMemberAccountRequest) Validate() error {
	return dara.Validate(s)
}
