// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFactTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateFactTableResponseBody
	GetCode() *string
	SetData(v *UpdateFactTableResponseBodyData) *UpdateFactTableResponseBody
	GetData() *UpdateFactTableResponseBodyData
	SetHttpStatusCode(v int32) *UpdateFactTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateFactTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateFactTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateFactTableResponseBody
	GetSuccess() *bool
}

type UpdateFactTableResponseBody struct {
	// 请求结果码。请求失败时结合 Message 排查参数、权限或业务校验错误。
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 本次保存的事实表草稿标识。
	Data *UpdateFactTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 本次请求的 HTTP 状态码。业务是否成功以 Success 和具体操作结果为准。
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// 请求结果说明。请求失败时请结合 Code 和 RequestId 定位问题。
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
	// 本次请求是否成功。false 时检查 Code 和 Message。true 时读取 Data。
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateFactTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateFactTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateFactTableResponseBody) GetData() *UpdateFactTableResponseBodyData {
	return s.Data
}

func (s *UpdateFactTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateFactTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateFactTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateFactTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateFactTableResponseBody) SetCode(v string) *UpdateFactTableResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateFactTableResponseBody) SetData(v *UpdateFactTableResponseBodyData) *UpdateFactTableResponseBody {
	s.Data = v
	return s
}

func (s *UpdateFactTableResponseBody) SetHttpStatusCode(v int32) *UpdateFactTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateFactTableResponseBody) SetMessage(v string) *UpdateFactTableResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateFactTableResponseBody) SetRequestId(v string) *UpdateFactTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateFactTableResponseBody) SetSuccess(v bool) *UpdateFactTableResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateFactTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateFactTableResponseBodyData struct {
	// 事实表 ID。调用 SubmitFactTable 时传给 ModelId。
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
}

func (s UpdateFactTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateFactTableResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateFactTableResponseBodyData) SetModelId(v int64) *UpdateFactTableResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *UpdateFactTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
