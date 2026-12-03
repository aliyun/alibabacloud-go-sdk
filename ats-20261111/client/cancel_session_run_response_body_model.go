// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelSessionRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CancelSessionRunResponseBodyData) *CancelSessionRunResponseBody
	GetData() *CancelSessionRunResponseBodyData
	SetRequestId(v string) *CancelSessionRunResponseBody
	GetRequestId() *string
}

type CancelSessionRunResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *CancelSessionRunResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CancelSessionRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelSessionRunResponseBody) GoString() string {
	return s.String()
}

func (s *CancelSessionRunResponseBody) GetData() *CancelSessionRunResponseBodyData {
	return s.Data
}

func (s *CancelSessionRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelSessionRunResponseBody) SetData(v *CancelSessionRunResponseBodyData) *CancelSessionRunResponseBody {
	s.Data = v
	return s
}

func (s *CancelSessionRunResponseBody) SetRequestId(v string) *CancelSessionRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelSessionRunResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CancelSessionRunResponseBodyData struct {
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
	// 本次观察到的状态。cancel_requested 后可接回原轮事件流或查询 GetSession。
	//
	// This parameter is required.
	//
	// example:
	//
	// accepted
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CancelSessionRunResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CancelSessionRunResponseBodyData) GoString() string {
	return s.String()
}

func (s *CancelSessionRunResponseBodyData) GetRunId() *string {
	return s.RunId
}

func (s *CancelSessionRunResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *CancelSessionRunResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CancelSessionRunResponseBodyData) SetRunId(v string) *CancelSessionRunResponseBodyData {
	s.RunId = &v
	return s
}

func (s *CancelSessionRunResponseBodyData) SetSessionId(v string) *CancelSessionRunResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *CancelSessionRunResponseBodyData) SetStatus(v string) *CancelSessionRunResponseBodyData {
	s.Status = &v
	return s
}

func (s *CancelSessionRunResponseBodyData) Validate() error {
	return dara.Validate(s)
}
