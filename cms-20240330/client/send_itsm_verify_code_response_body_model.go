// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendItsmVerifyCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *SendItsmVerifyCodeResponseBody
	GetMessage() *string
	SetRequestId(v string) *SendItsmVerifyCodeResponseBody
	GetRequestId() *string
}

type SendItsmVerifyCodeResponseBody struct {
	// The processing result of the request to send the verification code. If the request is processed successfully, `success` is returned.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 01A2B345-678C-4DEF-8A90-BC1234567DEF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SendItsmVerifyCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendItsmVerifyCodeResponseBody) GoString() string {
	return s.String()
}

func (s *SendItsmVerifyCodeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SendItsmVerifyCodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendItsmVerifyCodeResponseBody) SetMessage(v string) *SendItsmVerifyCodeResponseBody {
	s.Message = &v
	return s
}

func (s *SendItsmVerifyCodeResponseBody) SetRequestId(v string) *SendItsmVerifyCodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendItsmVerifyCodeResponseBody) Validate() error {
	return dara.Validate(s)
}
