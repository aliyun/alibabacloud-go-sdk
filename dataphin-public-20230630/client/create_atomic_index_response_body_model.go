// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateAtomicIndexResponseBody
	GetCode() *string
	SetData(v *CreateAtomicIndexResponseBodyData) *CreateAtomicIndexResponseBody
	GetData() *CreateAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *CreateAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateAtomicIndexResponseBody
	GetSuccess() *bool
}

type CreateAtomicIndexResponseBody struct {
	// 请求结果码。请求失败时结合 Message 排查参数、权限或业务校验错误。
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 本次保存的原子指标草稿标识。
	Data *CreateAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s CreateAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateAtomicIndexResponseBody) GetData() *CreateAtomicIndexResponseBodyData {
	return s.Data
}

func (s *CreateAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateAtomicIndexResponseBody) SetCode(v string) *CreateAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetData(v *CreateAtomicIndexResponseBodyData) *CreateAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetHttpStatusCode(v int32) *CreateAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetMessage(v string) *CreateAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetRequestId(v string) *CreateAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetSuccess(v bool) *CreateAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAtomicIndexResponseBodyData struct {
	// 原子指标 ID。调用 SubmitAtomicIndex 时传给 AtomicIndexId。
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
}

func (s CreateAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexResponseBodyData) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *CreateAtomicIndexResponseBodyData) SetAtomicIndexId(v int64) *CreateAtomicIndexResponseBodyData {
	s.AtomicIndexId = &v
	return s
}

func (s *CreateAtomicIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
