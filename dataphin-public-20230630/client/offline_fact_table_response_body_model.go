// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineFactTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *OfflineFactTableResponseBody
	GetCode() *string
	SetData(v *OfflineFactTableResponseBodyData) *OfflineFactTableResponseBody
	GetData() *OfflineFactTableResponseBodyData
	SetHttpStatusCode(v int32) *OfflineFactTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *OfflineFactTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *OfflineFactTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *OfflineFactTableResponseBody
	GetSuccess() *bool
}

type OfflineFactTableResponseBody struct {
	// 请求结果码。请求失败时结合 Message 排查参数、权限或业务校验错误。
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 受理结果。请保存 SubmissionId，调用 GetModelAsyncResult 查询最终状态。
	Data *OfflineFactTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s OfflineFactTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OfflineFactTableResponseBody) GoString() string {
	return s.String()
}

func (s *OfflineFactTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *OfflineFactTableResponseBody) GetData() *OfflineFactTableResponseBodyData {
	return s.Data
}

func (s *OfflineFactTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OfflineFactTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OfflineFactTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OfflineFactTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *OfflineFactTableResponseBody) SetCode(v string) *OfflineFactTableResponseBody {
	s.Code = &v
	return s
}

func (s *OfflineFactTableResponseBody) SetData(v *OfflineFactTableResponseBodyData) *OfflineFactTableResponseBody {
	s.Data = v
	return s
}

func (s *OfflineFactTableResponseBody) SetHttpStatusCode(v int32) *OfflineFactTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *OfflineFactTableResponseBody) SetMessage(v string) *OfflineFactTableResponseBody {
	s.Message = &v
	return s
}

func (s *OfflineFactTableResponseBody) SetRequestId(v string) *OfflineFactTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *OfflineFactTableResponseBody) SetSuccess(v bool) *OfflineFactTableResponseBody {
	s.Success = &v
	return s
}

func (s *OfflineFactTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OfflineFactTableResponseBodyData struct {
	// 本次操作的异步查询凭证。完整保留 S_ 或 T_ 前缀和后续字符，连同原 ProjectId、租户和操作用户传给 GetModelAsyncResult。
	//
	// example:
	//
	// T_14151
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s OfflineFactTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OfflineFactTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *OfflineFactTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *OfflineFactTableResponseBodyData) SetSubmissionId(v string) *OfflineFactTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *OfflineFactTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
