// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRCSResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *SendRCSResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *SendRCSResponseBody
	GetCode() *string
	SetData(v map[string]interface{}) *SendRCSResponseBody
	GetData() map[string]interface{}
	SetMessage(v string) *SendRCSResponseBody
	GetMessage() *string
	SetRequestId(v string) *SendRCSResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SendRCSResponseBody
	GetSuccess() *bool
}

type SendRCSResponseBody struct {
	// The detailed information returned when access is denied.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data. For more information, see the Data response data structure description below.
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

func (s SendRCSResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendRCSResponseBody) GoString() string {
	return s.String()
}

func (s *SendRCSResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *SendRCSResponseBody) GetCode() *string {
	return s.Code
}

func (s *SendRCSResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *SendRCSResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SendRCSResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendRCSResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SendRCSResponseBody) SetAccessDeniedDetail(v string) *SendRCSResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *SendRCSResponseBody) SetCode(v string) *SendRCSResponseBody {
	s.Code = &v
	return s
}

func (s *SendRCSResponseBody) SetData(v map[string]interface{}) *SendRCSResponseBody {
	s.Data = v
	return s
}

func (s *SendRCSResponseBody) SetMessage(v string) *SendRCSResponseBody {
	s.Message = &v
	return s
}

func (s *SendRCSResponseBody) SetRequestId(v string) *SendRCSResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendRCSResponseBody) SetSuccess(v bool) *SendRCSResponseBody {
	s.Success = &v
	return s
}

func (s *SendRCSResponseBody) Validate() error {
	return dara.Validate(s)
}
