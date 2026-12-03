// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendChatappMassMessageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *SendChatappMassMessageResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *SendChatappMassMessageResponseBody
	GetCode() *string
	SetGroupMessageId(v string) *SendChatappMassMessageResponseBody
	GetGroupMessageId() *string
	SetMessage(v string) *SendChatappMassMessageResponseBody
	GetMessage() *string
	SetRequestId(v string) *SendChatappMassMessageResponseBody
	GetRequestId() *string
}

type SendChatappMassMessageResponseBody struct {
	// The details of the access denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code.
	//
	// - A return value of OK indicates that the request was successful.
	//
	// - For other error codes, see [Error code list](https://help.aliyun.com/document_detail/196974.html).
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The batch message ID.
	//
	// example:
	//
	// 890000010002****
	GroupMessageId *string `json:"GroupMessageId,omitempty" xml:"GroupMessageId,omitempty"`
	// The error message.
	//
	// example:
	//
	// User not authorized to operate on the specified resource.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 90E63D28-E31D-1EB2-8939-A9486641****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SendChatappMassMessageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendChatappMassMessageResponseBody) GoString() string {
	return s.String()
}

func (s *SendChatappMassMessageResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *SendChatappMassMessageResponseBody) GetCode() *string {
	return s.Code
}

func (s *SendChatappMassMessageResponseBody) GetGroupMessageId() *string {
	return s.GroupMessageId
}

func (s *SendChatappMassMessageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SendChatappMassMessageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendChatappMassMessageResponseBody) SetAccessDeniedDetail(v string) *SendChatappMassMessageResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *SendChatappMassMessageResponseBody) SetCode(v string) *SendChatappMassMessageResponseBody {
	s.Code = &v
	return s
}

func (s *SendChatappMassMessageResponseBody) SetGroupMessageId(v string) *SendChatappMassMessageResponseBody {
	s.GroupMessageId = &v
	return s
}

func (s *SendChatappMassMessageResponseBody) SetMessage(v string) *SendChatappMassMessageResponseBody {
	s.Message = &v
	return s
}

func (s *SendChatappMassMessageResponseBody) SetRequestId(v string) *SendChatappMassMessageResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendChatappMassMessageResponseBody) Validate() error {
	return dara.Validate(s)
}
