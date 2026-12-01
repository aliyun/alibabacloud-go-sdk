// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStreamVoiceHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *StreamVoiceHeaders
	GetCommonHeaders() map[string]*string
	SetXGWAccess(v string) *StreamVoiceHeaders
	GetXGWAccess() *string
	SetXGWNonce(v string) *StreamVoiceHeaders
	GetXGWNonce() *string
	SetXGWProtocol(v string) *StreamVoiceHeaders
	GetXGWProtocol() *string
	SetXGWSignature(v string) *StreamVoiceHeaders
	GetXGWSignature() *string
	SetXGWTimestamp(v string) *StreamVoiceHeaders
	GetXGWTimestamp() *string
	SetXRequestId(v string) *StreamVoiceHeaders
	GetXRequestId() *string
}

type StreamVoiceHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The required business gateway AccessKey ID for the handshake. Used to identify the tenant and credentials. Its purpose differs from the Alibaba Cloud API AccessKey ID. The business gateway AccessKey Secret is used only on the client side to calculate the signature and is not sent.
	//
	// This parameter is required.
	//
	// example:
	//
	// your-gateway-access-key
	XGWAccess *string `json:"X-GW-Access,omitempty" xml:"X-GW-Access,omitempty"`
	// Required for the handshake. A one-time random string. The original value participates in the business signature. Regenerate for each reconnection. The original handshake signature cannot be replayed.
	//
	// This parameter is required.
	//
	// example:
	//
	// 52dfc129-d1be-49c9-9e14-09590d878b2a
	XGWNonce *string `json:"X-GW-Nonce,omitempty" xml:"X-GW-Nonce,omitempty"`
	// Optional. Pass aliyun-roa for the current public lower camel case field protocol. When omitted, the legacy compatible protocol with different field naming is used. The selection made during the handshake applies to the current connection and cannot be switched in subsequent frames. This header does not participate in X-GW signing.
	//
	// example:
	//
	// aliyun-roa
	XGWProtocol *string `json:"X-GW-Protocol,omitempty" xml:"X-GW-Protocol,omitempty"`
	// Required for the handshake. A 64-character lowercase hexadecimal HMAC-SHA256 signature. The string to sign consists of GET, the actual path, the canonicalized actual query, the SHA-256 lowercase digest of the empty request body, the timestamp, and the nonce, joined by line breaks. Sign the UTF-8 bytes of the string to sign using the business gateway AccessKey Secret. The Alibaba Cloud API signature is generated separately.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0000000000000000000000000000000000000000000000000000000000000000
	XGWSignature *string `json:"X-GW-Signature,omitempty" xml:"X-GW-Signature,omitempty"`
	// Required for the handshake. The numeric string of the current Unix millisecond timestamp. The original value participates in the business signature. Re-sign after updating for each reconnection.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1800000000000
	XGWTimestamp *string `json:"X-GW-Timestamp,omitempty" xml:"X-GW-Timestamp,omitempty"`
	// Optional connection-level correlation ID. When omitted, a server-side diagnostic ID is generated. When explicitly provided, only one 1-128 character [A-Za-z0-9._:-] string is allowed. The gw-ingress- prefix is reserved for the service. Returns HTTP 400 if the format is invalid or multiple values are provided. Use run-task.communication.requestId for the business request ID of each turn.
	//
	// example:
	//
	// voice-connection-001
	XRequestId *string `json:"X-Request-Id,omitempty" xml:"X-Request-Id,omitempty"`
}

func (s StreamVoiceHeaders) String() string {
	return dara.Prettify(s)
}

func (s StreamVoiceHeaders) GoString() string {
	return s.String()
}

func (s *StreamVoiceHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *StreamVoiceHeaders) GetXGWAccess() *string {
	return s.XGWAccess
}

func (s *StreamVoiceHeaders) GetXGWNonce() *string {
	return s.XGWNonce
}

func (s *StreamVoiceHeaders) GetXGWProtocol() *string {
	return s.XGWProtocol
}

func (s *StreamVoiceHeaders) GetXGWSignature() *string {
	return s.XGWSignature
}

func (s *StreamVoiceHeaders) GetXGWTimestamp() *string {
	return s.XGWTimestamp
}

func (s *StreamVoiceHeaders) GetXRequestId() *string {
	return s.XRequestId
}

func (s *StreamVoiceHeaders) SetCommonHeaders(v map[string]*string) *StreamVoiceHeaders {
	s.CommonHeaders = v
	return s
}

func (s *StreamVoiceHeaders) SetXGWAccess(v string) *StreamVoiceHeaders {
	s.XGWAccess = &v
	return s
}

func (s *StreamVoiceHeaders) SetXGWNonce(v string) *StreamVoiceHeaders {
	s.XGWNonce = &v
	return s
}

func (s *StreamVoiceHeaders) SetXGWProtocol(v string) *StreamVoiceHeaders {
	s.XGWProtocol = &v
	return s
}

func (s *StreamVoiceHeaders) SetXGWSignature(v string) *StreamVoiceHeaders {
	s.XGWSignature = &v
	return s
}

func (s *StreamVoiceHeaders) SetXGWTimestamp(v string) *StreamVoiceHeaders {
	s.XGWTimestamp = &v
	return s
}

func (s *StreamVoiceHeaders) SetXRequestId(v string) *StreamVoiceHeaders {
	s.XRequestId = &v
	return s
}

func (s *StreamVoiceHeaders) Validate() error {
	return dara.Validate(s)
}
