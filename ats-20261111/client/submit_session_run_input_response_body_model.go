// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSessionRunInputResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *SubmitSessionRunInputResponseBodyData) *SubmitSessionRunInputResponseBody
	GetData() *SubmitSessionRunInputResponseBodyData
	SetRequestId(v string) *SubmitSessionRunInputResponseBody
	GetRequestId() *string
}

type SubmitSessionRunInputResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *SubmitSessionRunInputResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitSessionRunInputResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitSessionRunInputResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitSessionRunInputResponseBody) GetData() *SubmitSessionRunInputResponseBodyData {
	return s.Data
}

func (s *SubmitSessionRunInputResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitSessionRunInputResponseBody) SetData(v *SubmitSessionRunInputResponseBodyData) *SubmitSessionRunInputResponseBody {
	s.Data = v
	return s
}

func (s *SubmitSessionRunInputResponseBody) SetRequestId(v string) *SubmitSessionRunInputResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitSessionRunInputResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitSessionRunInputResponseBodyData struct {
	// 调用方提交的补充输入标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 3be6bfba-66b0-524a-8e02-c5a88f5b71dc
	InputId *string `json:"InputId,omitempty" xml:"InputId,omitempty"`
	// 该输入在目标轮内的受理顺序，从 1 开始。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Ordinal *int64 `json:"Ordinal,omitempty" xml:"Ordinal,omitempty"`
	// 运行 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1cf936e7-dad9-5e91-97aa-b50a6c958174
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// 会话 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// b2a5b118-684c-513f-80c0-5265081790a8
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// 这条补充输入的处理状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// accepted
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s SubmitSessionRunInputResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitSessionRunInputResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitSessionRunInputResponseBodyData) GetInputId() *string {
	return s.InputId
}

func (s *SubmitSessionRunInputResponseBodyData) GetOrdinal() *int64 {
	return s.Ordinal
}

func (s *SubmitSessionRunInputResponseBodyData) GetRunId() *string {
	return s.RunId
}

func (s *SubmitSessionRunInputResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *SubmitSessionRunInputResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *SubmitSessionRunInputResponseBodyData) SetInputId(v string) *SubmitSessionRunInputResponseBodyData {
	s.InputId = &v
	return s
}

func (s *SubmitSessionRunInputResponseBodyData) SetOrdinal(v int64) *SubmitSessionRunInputResponseBodyData {
	s.Ordinal = &v
	return s
}

func (s *SubmitSessionRunInputResponseBodyData) SetRunId(v string) *SubmitSessionRunInputResponseBodyData {
	s.RunId = &v
	return s
}

func (s *SubmitSessionRunInputResponseBodyData) SetSessionId(v string) *SubmitSessionRunInputResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *SubmitSessionRunInputResponseBodyData) SetStatus(v string) *SubmitSessionRunInputResponseBodyData {
	s.Status = &v
	return s
}

func (s *SubmitSessionRunInputResponseBodyData) Validate() error {
	return dara.Validate(s)
}
