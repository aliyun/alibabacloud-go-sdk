// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestFailoverResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *TestFailoverResponseBody
	GetCode() *string
	SetMessage(v string) *TestFailoverResponseBody
	GetMessage() *string
	SetRequestId(v string) *TestFailoverResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TestFailoverResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *TestFailoverResponseBody
	GetTaskId() *string
}

type TestFailoverResponseBody struct {
	// Error code
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Error message
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Unique request ID.
	//
	// example:
	//
	// 6758891B-CF5A-5CA6-BF59-633573B91140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Whether the call was successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// Task ID.
	//
	// example:
	//
	// t-000h3k00ckeknbukn5a5
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s TestFailoverResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TestFailoverResponseBody) GoString() string {
	return s.String()
}

func (s *TestFailoverResponseBody) GetCode() *string {
	return s.Code
}

func (s *TestFailoverResponseBody) GetMessage() *string {
	return s.Message
}

func (s *TestFailoverResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TestFailoverResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TestFailoverResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *TestFailoverResponseBody) SetCode(v string) *TestFailoverResponseBody {
	s.Code = &v
	return s
}

func (s *TestFailoverResponseBody) SetMessage(v string) *TestFailoverResponseBody {
	s.Message = &v
	return s
}

func (s *TestFailoverResponseBody) SetRequestId(v string) *TestFailoverResponseBody {
	s.RequestId = &v
	return s
}

func (s *TestFailoverResponseBody) SetSuccess(v bool) *TestFailoverResponseBody {
	s.Success = &v
	return s
}

func (s *TestFailoverResponseBody) SetTaskId(v string) *TestFailoverResponseBody {
	s.TaskId = &v
	return s
}

func (s *TestFailoverResponseBody) Validate() error {
	return dara.Validate(s)
}
