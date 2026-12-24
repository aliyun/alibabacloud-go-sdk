// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProxyApiForMemberAccountResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *ProxyApiForMemberAccountResponseBody
	GetData() *string
	SetRequestId(v string) *ProxyApiForMemberAccountResponseBody
	GetRequestId() *string
}

type ProxyApiForMemberAccountResponseBody struct {
	// The response content of the proxied API, returned as a JSON string. Exceptions captured during proxy execution are also serialized into this field.
	//
	// example:
	//
	// {"body":{"requestId":"B8E87A64-C589-53F2-A710-EB6D1D0C69E4","tagKeys":["test_key"]},"headers":{"content-type":"application/json"},"statusCode":200}
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// Id of the request
	//
	// example:
	//
	// D4E8B2C1-6F3A-52D7-9C40-81A57E2F6B94
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ProxyApiForMemberAccountResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ProxyApiForMemberAccountResponseBody) GoString() string {
	return s.String()
}

func (s *ProxyApiForMemberAccountResponseBody) GetData() *string {
	return s.Data
}

func (s *ProxyApiForMemberAccountResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ProxyApiForMemberAccountResponseBody) SetData(v string) *ProxyApiForMemberAccountResponseBody {
	s.Data = &v
	return s
}

func (s *ProxyApiForMemberAccountResponseBody) SetRequestId(v string) *ProxyApiForMemberAccountResponseBody {
	s.RequestId = &v
	return s
}

func (s *ProxyApiForMemberAccountResponseBody) Validate() error {
	return dara.Validate(s)
}
