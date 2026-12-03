// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCommitFailoverResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CommitFailoverResponseBody
	GetCode() *string
	SetMessage(v string) *CommitFailoverResponseBody
	GetMessage() *string
	SetRequestId(v string) *CommitFailoverResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CommitFailoverResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *CommitFailoverResponseBody
	GetTaskId() *string
}

type CommitFailoverResponseBody struct {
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
	// 18603D03-FEA4-5FA8-878F-B03F11578F5F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-0007wl5r0hvxrj68rrbg
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CommitFailoverResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CommitFailoverResponseBody) GoString() string {
	return s.String()
}

func (s *CommitFailoverResponseBody) GetCode() *string {
	return s.Code
}

func (s *CommitFailoverResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CommitFailoverResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CommitFailoverResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CommitFailoverResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CommitFailoverResponseBody) SetCode(v string) *CommitFailoverResponseBody {
	s.Code = &v
	return s
}

func (s *CommitFailoverResponseBody) SetMessage(v string) *CommitFailoverResponseBody {
	s.Message = &v
	return s
}

func (s *CommitFailoverResponseBody) SetRequestId(v string) *CommitFailoverResponseBody {
	s.RequestId = &v
	return s
}

func (s *CommitFailoverResponseBody) SetSuccess(v bool) *CommitFailoverResponseBody {
	s.Success = &v
	return s
}

func (s *CommitFailoverResponseBody) SetTaskId(v string) *CommitFailoverResponseBody {
	s.TaskId = &v
	return s
}

func (s *CommitFailoverResponseBody) Validate() error {
	return dara.Validate(s)
}
