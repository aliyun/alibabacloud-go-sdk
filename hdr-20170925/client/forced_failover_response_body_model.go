// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForcedFailoverResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ForcedFailoverResponseBody
	GetCode() *string
	SetMessage(v string) *ForcedFailoverResponseBody
	GetMessage() *string
	SetRequestId(v string) *ForcedFailoverResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ForcedFailoverResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *ForcedFailoverResponseBody
	GetTaskId() *string
}

type ForcedFailoverResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 26DF0E81-08E2-5AE3-96AA-05F5F826261C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-000ios55mggw4ifiy3nc
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ForcedFailoverResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ForcedFailoverResponseBody) GoString() string {
	return s.String()
}

func (s *ForcedFailoverResponseBody) GetCode() *string {
	return s.Code
}

func (s *ForcedFailoverResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ForcedFailoverResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ForcedFailoverResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ForcedFailoverResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *ForcedFailoverResponseBody) SetCode(v string) *ForcedFailoverResponseBody {
	s.Code = &v
	return s
}

func (s *ForcedFailoverResponseBody) SetMessage(v string) *ForcedFailoverResponseBody {
	s.Message = &v
	return s
}

func (s *ForcedFailoverResponseBody) SetRequestId(v string) *ForcedFailoverResponseBody {
	s.RequestId = &v
	return s
}

func (s *ForcedFailoverResponseBody) SetSuccess(v bool) *ForcedFailoverResponseBody {
	s.Success = &v
	return s
}

func (s *ForcedFailoverResponseBody) SetTaskId(v string) *ForcedFailoverResponseBody {
	s.TaskId = &v
	return s
}

func (s *ForcedFailoverResponseBody) Validate() error {
	return dara.Validate(s)
}
