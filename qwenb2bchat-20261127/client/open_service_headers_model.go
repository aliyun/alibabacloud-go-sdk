// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenServiceHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *OpenServiceHeaders
	GetCommonHeaders() map[string]*string
	SetXGWAccess(v string) *OpenServiceHeaders
	GetXGWAccess() *string
	SetXGWNonce(v string) *OpenServiceHeaders
	GetXGWNonce() *string
	SetXGWSignature(v string) *OpenServiceHeaders
	GetXGWSignature() *string
	SetXGWTimestamp(v string) *OpenServiceHeaders
	GetXGWTimestamp() *string
	SetXRequestId(v string) *OpenServiceHeaders
	GetXRequestId() *string
}

type OpenServiceHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The access AK used for legacy tenant signatures. Omit this header during pre-release self-service activation and probing.
	//
	// example:
	//
	// your-gateway-access-key
	XGWAccess *string `json:"X-GW-Access,omitempty" xml:"X-GW-Access,omitempty"`
	// The request random string used for legacy tenant signatures, regenerated for each request. Omit this header during pre-release self-service activation and probing.
	//
	// example:
	//
	// cbe5a839-2a4e-4992-a621-10f1ba894cd8
	XGWNonce *string `json:"X-GW-Nonce,omitempty" xml:"X-GW-Nonce,omitempty"`
	// The HMAC-SHA256 signature used for legacy tenant signatures, represented as a 64-character lowercase hexadecimal string. Omit this header during pre-release self-service activation and probing.
	//
	// example:
	//
	// 0000000000000000000000000000000000000000000000000000000000000000
	XGWSignature *string `json:"X-GW-Signature,omitempty" xml:"X-GW-Signature,omitempty"`
	// The UNIX timestamp in milliseconds used for legacy tenant signatures. Omit this header during pre-release self-service activation and probing.
	//
	// example:
	//
	// 1800000000000
	XGWTimestamp *string `json:"X-GW-Timestamp,omitempty" xml:"X-GW-Timestamp,omitempty"`
	// The required customer request correlation ID. Exactly one value is allowed, matching `[A-Za-z0-9._:-]{1,128}`. The server-reserved prefix `gw-ingress-` cannot be used. It is used only to correlate this call, and is not an order ID or an idempotency token.
	//
	// This parameter is required.
	//
	// example:
	//
	// open-service-001
	XRequestId *string `json:"X-Request-Id,omitempty" xml:"X-Request-Id,omitempty"`
}

func (s OpenServiceHeaders) String() string {
	return dara.Prettify(s)
}

func (s OpenServiceHeaders) GoString() string {
	return s.String()
}

func (s *OpenServiceHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *OpenServiceHeaders) GetXGWAccess() *string {
	return s.XGWAccess
}

func (s *OpenServiceHeaders) GetXGWNonce() *string {
	return s.XGWNonce
}

func (s *OpenServiceHeaders) GetXGWSignature() *string {
	return s.XGWSignature
}

func (s *OpenServiceHeaders) GetXGWTimestamp() *string {
	return s.XGWTimestamp
}

func (s *OpenServiceHeaders) GetXRequestId() *string {
	return s.XRequestId
}

func (s *OpenServiceHeaders) SetCommonHeaders(v map[string]*string) *OpenServiceHeaders {
	s.CommonHeaders = v
	return s
}

func (s *OpenServiceHeaders) SetXGWAccess(v string) *OpenServiceHeaders {
	s.XGWAccess = &v
	return s
}

func (s *OpenServiceHeaders) SetXGWNonce(v string) *OpenServiceHeaders {
	s.XGWNonce = &v
	return s
}

func (s *OpenServiceHeaders) SetXGWSignature(v string) *OpenServiceHeaders {
	s.XGWSignature = &v
	return s
}

func (s *OpenServiceHeaders) SetXGWTimestamp(v string) *OpenServiceHeaders {
	s.XGWTimestamp = &v
	return s
}

func (s *OpenServiceHeaders) SetXRequestId(v string) *OpenServiceHeaders {
	s.XRequestId = &v
	return s
}

func (s *OpenServiceHeaders) Validate() error {
	return dara.Validate(s)
}
