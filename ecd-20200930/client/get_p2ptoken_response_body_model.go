// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetP2PTokenResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetP2PToken(v string) *GetP2PTokenResponseBody
	GetP2PToken() *string
	SetRequestId(v string) *GetP2PTokenResponseBody
	GetRequestId() *string
}

type GetP2PTokenResponseBody struct {
	// The short-lived P2P credential, which is valid for 10 minutes.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	P2PToken *string `json:"P2PToken,omitempty" xml:"P2PToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetP2PTokenResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetP2PTokenResponseBody) GoString() string {
	return s.String()
}

func (s *GetP2PTokenResponseBody) GetP2PToken() *string {
	return s.P2PToken
}

func (s *GetP2PTokenResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetP2PTokenResponseBody) SetP2PToken(v string) *GetP2PTokenResponseBody {
	s.P2PToken = &v
	return s
}

func (s *GetP2PTokenResponseBody) SetRequestId(v string) *GetP2PTokenResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetP2PTokenResponseBody) Validate() error {
	return dara.Validate(s)
}
