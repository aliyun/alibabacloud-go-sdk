// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ChatHeaders
	GetCommonHeaders() map[string]*string
	SetAccept(v string) *ChatHeaders
	GetAccept() *string
	SetXDashScopeSSE(v string) *ChatHeaders
	GetXDashScopeSSE() *string
	SetXGWAccess(v string) *ChatHeaders
	GetXGWAccess() *string
	SetXGWNonce(v string) *ChatHeaders
	GetXGWNonce() *string
	SetXGWProtocol(v string) *ChatHeaders
	GetXGWProtocol() *string
	SetXGWSignature(v string) *ChatHeaders
	GetXGWSignature() *string
	SetXGWTimestamp(v string) *ChatHeaders
	GetXGWTimestamp() *string
	SetXRequestId(v string) *ChatHeaders
	GetXRequestId() *string
}

type ChatHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// Optional. You can pass application/json for a complete JSON response or text/event-stream for SSE. The client must specify the response format by using the boolean parameter params.responseStreaming in the body.
	//
	// example:
	//
	// application/json
	Accept *string `json:"Accept,omitempty" xml:"Accept,omitempty"`
	// Optional. A value of enable indicates SSE. For each request, you must explicitly specify the boolean parameter params.responseStreaming in the body. This header does not replace X-GW-Protocol or the X-GW signature.
	//
	// example:
	//
	// enable
	XDashScopeSSE *string `json:"X-DashScope-SSE,omitempty" xml:"X-DashScope-SSE,omitempty"`
	// Required. The business gateway AK issued by the service provider, which is used to identify the tenant and business credentials. It is not the Alibaba Cloud AK used for POP authentication. Pass only one non-empty value each time. The business SK is used only on the client side to calculate the signature and is not sent with the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-gateway-access
	XGWAccess *string `json:"X-GW-Access,omitempty" xml:"X-GW-Access,omitempty"`
	// Required. A unique and non-empty random string for each attempt, such as a UUID. Old signatures cannot be replayed. Regenerate the nonce, timestamp, and signature for retries.
	//
	// This parameter is required.
	//
	// example:
	//
	// c093adf9-287a-4684-982a-1aea5a248c2e
	XGWNonce *string `json:"X-GW-Nonce,omitempty" xml:"X-GW-Nonce,omitempty"`
	// For lower camel case requests and responses in this document, you must explicitly pass aliyun-roa, and pass it only once. If omitted, the legacy protocol is selected, and you cannot directly copy the lower camel case body. This header does not participate in the business HMAC and does not replace POP authentication or X-GW-	- business signatures.
	//
	// example:
	//
	// aliyun-roa
	XGWProtocol *string `json:"X-GW-Protocol,omitempty" xml:"X-GW-Protocol,omitempty"`
	// Required. A 64-character lowercase hexadecimal HMAC-SHA256 signature calculated by using the business gateway SK. The six segments are concatenated with line feeds without a trailing line feed: METHOD, PATH, CANONICAL_QUERY, BODY_SHA256_HEX, TIMESTAMP, and NONCE. The original query string is split by &, empty items are removed, and the items are sorted in lexicographical order without decoding or re-encoding. The body is digested based on the actual UTF-8 bytes sent. For specific dual-signature examples, see the API operation description.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0000000000000000000000000000000000000000000000000000000000000000
	XGWSignature *string `json:"X-GW-Signature,omitempty" xml:"X-GW-Signature,omitempty"`
	// Required. A numeric string representing the current Unix millisecond timestamp. The valid time window depends on the credential configuration. The signature canonical string uses the exact same string as this header. Regenerate the timestamp, nonce, and signature for each retry.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1794787200000
	XGWTimestamp *string `json:"X-GW-Timestamp,omitempty" xml:"X-GW-Timestamp,omitempty"`
	// Required. Exactly one value is allowed, and it must be exactly the same as communication.requestId. The format is [A-Za-z0-9._:-]{1,128}. The reserved prefix gw-ingress- is not allowed. Example: chat-20261118-001. This is a business correlation ID and does not guarantee that a repeated request is executed only once.
	//
	// This parameter is required.
	//
	// example:
	//
	// req-example-001
	XRequestId *string `json:"X-Request-Id,omitempty" xml:"X-Request-Id,omitempty"`
}

func (s ChatHeaders) String() string {
	return dara.Prettify(s)
}

func (s ChatHeaders) GoString() string {
	return s.String()
}

func (s *ChatHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ChatHeaders) GetAccept() *string {
	return s.Accept
}

func (s *ChatHeaders) GetXDashScopeSSE() *string {
	return s.XDashScopeSSE
}

func (s *ChatHeaders) GetXGWAccess() *string {
	return s.XGWAccess
}

func (s *ChatHeaders) GetXGWNonce() *string {
	return s.XGWNonce
}

func (s *ChatHeaders) GetXGWProtocol() *string {
	return s.XGWProtocol
}

func (s *ChatHeaders) GetXGWSignature() *string {
	return s.XGWSignature
}

func (s *ChatHeaders) GetXGWTimestamp() *string {
	return s.XGWTimestamp
}

func (s *ChatHeaders) GetXRequestId() *string {
	return s.XRequestId
}

func (s *ChatHeaders) SetCommonHeaders(v map[string]*string) *ChatHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ChatHeaders) SetAccept(v string) *ChatHeaders {
	s.Accept = &v
	return s
}

func (s *ChatHeaders) SetXDashScopeSSE(v string) *ChatHeaders {
	s.XDashScopeSSE = &v
	return s
}

func (s *ChatHeaders) SetXGWAccess(v string) *ChatHeaders {
	s.XGWAccess = &v
	return s
}

func (s *ChatHeaders) SetXGWNonce(v string) *ChatHeaders {
	s.XGWNonce = &v
	return s
}

func (s *ChatHeaders) SetXGWProtocol(v string) *ChatHeaders {
	s.XGWProtocol = &v
	return s
}

func (s *ChatHeaders) SetXGWSignature(v string) *ChatHeaders {
	s.XGWSignature = &v
	return s
}

func (s *ChatHeaders) SetXGWTimestamp(v string) *ChatHeaders {
	s.XGWTimestamp = &v
	return s
}

func (s *ChatHeaders) SetXRequestId(v string) *ChatHeaders {
	s.XRequestId = &v
	return s
}

func (s *ChatHeaders) Validate() error {
	return dara.Validate(s)
}
