// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRCSReplyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *SendRCSReplyResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *SendRCSReplyResponseBody
	GetCode() *string
	SetData(v map[string]interface{}) *SendRCSReplyResponseBody
	GetData() map[string]interface{}
	SetMessage(v string) *SendRCSReplyResponseBody
	GetMessage() *string
	SetRequestId(v string) *SendRCSReplyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SendRCSReplyResponseBody
	GetSuccess() *bool
}

type SendRCSReplyResponseBody struct {
	// The detailed information returned when access is denied.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code of the request. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data. For more information, see the Data response structure description below.
	Data map[string]interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// A90E4451-FED7-49D2-87C8-00700A8C4D0D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful.
	//
	// - **true**: The call is successful.
	//
	// - **false**: The call fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SendRCSReplyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendRCSReplyResponseBody) GoString() string {
	return s.String()
}

func (s *SendRCSReplyResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *SendRCSReplyResponseBody) GetCode() *string {
	return s.Code
}

func (s *SendRCSReplyResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *SendRCSReplyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SendRCSReplyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendRCSReplyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SendRCSReplyResponseBody) SetAccessDeniedDetail(v string) *SendRCSReplyResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *SendRCSReplyResponseBody) SetCode(v string) *SendRCSReplyResponseBody {
	s.Code = &v
	return s
}

func (s *SendRCSReplyResponseBody) SetData(v map[string]interface{}) *SendRCSReplyResponseBody {
	s.Data = v
	return s
}

func (s *SendRCSReplyResponseBody) SetMessage(v string) *SendRCSReplyResponseBody {
	s.Message = &v
	return s
}

func (s *SendRCSReplyResponseBody) SetRequestId(v string) *SendRCSReplyResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendRCSReplyResponseBody) SetSuccess(v bool) *SendRCSReplyResponseBody {
	s.Success = &v
	return s
}

func (s *SendRCSReplyResponseBody) Validate() error {
	return dara.Validate(s)
}
