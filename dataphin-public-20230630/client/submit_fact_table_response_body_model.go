// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitFactTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SubmitFactTableResponseBody
	GetCode() *string
	SetData(v *SubmitFactTableResponseBodyData) *SubmitFactTableResponseBody
	GetData() *SubmitFactTableResponseBodyData
	SetHttpStatusCode(v int32) *SubmitFactTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SubmitFactTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *SubmitFactTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitFactTableResponseBody
	GetSuccess() *bool
}

type SubmitFactTableResponseBody struct {
	// 请求结果码。请求失败时结合 Message 排查参数、权限或业务校验错误。
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 受理结果。请保存 SubmissionId，调用 GetModelAsyncResult 查询最终状态。
	Data *SubmitFactTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 本次请求的 HTTP 状态码。业务是否成功以 Success 和具体操作结果为准。
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// 请求结果说明。异步操作中各对象的失败原因另见 GetModelAsyncResult 返回的 Items[].ErrorMessage。
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// 本次请求的追踪 ID。排查接口错误时提供此值，不可用作模型 ID 或异步查询凭证。
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 本次请求是否成功。false 时检查 Code 和 Message。异步操作受理成功后还须查询最终状态。
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitFactTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitFactTableResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitFactTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *SubmitFactTableResponseBody) GetData() *SubmitFactTableResponseBodyData {
	return s.Data
}

func (s *SubmitFactTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SubmitFactTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SubmitFactTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitFactTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitFactTableResponseBody) SetCode(v string) *SubmitFactTableResponseBody {
	s.Code = &v
	return s
}

func (s *SubmitFactTableResponseBody) SetData(v *SubmitFactTableResponseBodyData) *SubmitFactTableResponseBody {
	s.Data = v
	return s
}

func (s *SubmitFactTableResponseBody) SetHttpStatusCode(v int32) *SubmitFactTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SubmitFactTableResponseBody) SetMessage(v string) *SubmitFactTableResponseBody {
	s.Message = &v
	return s
}

func (s *SubmitFactTableResponseBody) SetRequestId(v string) *SubmitFactTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitFactTableResponseBody) SetSuccess(v bool) *SubmitFactTableResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitFactTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitFactTableResponseBodyData struct {
	// 本次操作的异步查询凭证。完整保留 S_ 或 T_ 前缀和后续字符，连同原 ProjectId、租户和操作用户传给 GetModelAsyncResult。
	//
	// example:
	//
	// S_7357552985314048
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s SubmitFactTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitFactTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitFactTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *SubmitFactTableResponseBodyData) SetSubmissionId(v string) *SubmitFactTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *SubmitFactTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
