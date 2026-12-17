// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRcsMessageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *SendRcsMessageResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *SendRcsMessageResponseBody
	GetCode() *string
	SetMessage(v string) *SendRcsMessageResponseBody
	GetMessage() *string
	SetModel(v map[string]interface{}) *SendRcsMessageResponseBody
	GetModel() map[string]interface{}
	SetRequestId(v string) *SendRcsMessageResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SendRcsMessageResponseBody
	GetSuccess() *bool
}

type SendRcsMessageResponseBody struct {
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// example:
	//
	// 示例值
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// example:
	//
	// 示例值示例值
	Message   *string                `json:"Message,omitempty" xml:"Message,omitempty"`
	Model     map[string]interface{} `json:"Model,omitempty" xml:"Model,omitempty"`
	RequestId *string                `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SendRcsMessageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageResponseBody) GoString() string {
	return s.String()
}

func (s *SendRcsMessageResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *SendRcsMessageResponseBody) GetCode() *string {
	return s.Code
}

func (s *SendRcsMessageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SendRcsMessageResponseBody) GetModel() map[string]interface{} {
	return s.Model
}

func (s *SendRcsMessageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendRcsMessageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SendRcsMessageResponseBody) SetAccessDeniedDetail(v string) *SendRcsMessageResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *SendRcsMessageResponseBody) SetCode(v string) *SendRcsMessageResponseBody {
	s.Code = &v
	return s
}

func (s *SendRcsMessageResponseBody) SetMessage(v string) *SendRcsMessageResponseBody {
	s.Message = &v
	return s
}

func (s *SendRcsMessageResponseBody) SetModel(v map[string]interface{}) *SendRcsMessageResponseBody {
	s.Model = v
	return s
}

func (s *SendRcsMessageResponseBody) SetRequestId(v string) *SendRcsMessageResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendRcsMessageResponseBody) SetSuccess(v bool) *SendRcsMessageResponseBody {
	s.Success = &v
	return s
}

func (s *SendRcsMessageResponseBody) Validate() error {
	return dara.Validate(s)
}
