// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLlmFullDuplexCallOperateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *LlmFullDuplexCallOperateResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *LlmFullDuplexCallOperateResponseBody
	GetCode() *string
	SetData(v bool) *LlmFullDuplexCallOperateResponseBody
	GetData() *bool
	SetMessage(v string) *LlmFullDuplexCallOperateResponseBody
	GetMessage() *string
	SetRequestId(v string) *LlmFullDuplexCallOperateResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *LlmFullDuplexCallOperateResponseBody
	GetSuccess() *bool
}

type LlmFullDuplexCallOperateResponseBody struct {
	// The details of the access denial. This field is returned only when RAM authentication fails.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code. Success indicates that the request is successful.
	//
	// example:
	//
	// Sample value
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The command execution result.
	//
	// - **true**: The command is executed successfully.
	//
	// - **false**: The command execution fails.
	//
	// example:
	//
	// false
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The status code description.
	//
	// example:
	//
	// Sample value
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// Sample value
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API operation is called successfully. Valid values:
	//
	// - **true**: Successful.
	//
	// - **false**: Failed.
	//
	// example:
	//
	// false
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s LlmFullDuplexCallOperateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s LlmFullDuplexCallOperateResponseBody) GoString() string {
	return s.String()
}

func (s *LlmFullDuplexCallOperateResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *LlmFullDuplexCallOperateResponseBody) GetCode() *string {
	return s.Code
}

func (s *LlmFullDuplexCallOperateResponseBody) GetData() *bool {
	return s.Data
}

func (s *LlmFullDuplexCallOperateResponseBody) GetMessage() *string {
	return s.Message
}

func (s *LlmFullDuplexCallOperateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *LlmFullDuplexCallOperateResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *LlmFullDuplexCallOperateResponseBody) SetAccessDeniedDetail(v string) *LlmFullDuplexCallOperateResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *LlmFullDuplexCallOperateResponseBody) SetCode(v string) *LlmFullDuplexCallOperateResponseBody {
	s.Code = &v
	return s
}

func (s *LlmFullDuplexCallOperateResponseBody) SetData(v bool) *LlmFullDuplexCallOperateResponseBody {
	s.Data = &v
	return s
}

func (s *LlmFullDuplexCallOperateResponseBody) SetMessage(v string) *LlmFullDuplexCallOperateResponseBody {
	s.Message = &v
	return s
}

func (s *LlmFullDuplexCallOperateResponseBody) SetRequestId(v string) *LlmFullDuplexCallOperateResponseBody {
	s.RequestId = &v
	return s
}

func (s *LlmFullDuplexCallOperateResponseBody) SetSuccess(v bool) *LlmFullDuplexCallOperateResponseBody {
	s.Success = &v
	return s
}

func (s *LlmFullDuplexCallOperateResponseBody) Validate() error {
	return dara.Validate(s)
}
