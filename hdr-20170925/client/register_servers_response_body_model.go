// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRegisterServersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RegisterServersResponseBody
	GetCode() *string
	SetMessage(v string) *RegisterServersResponseBody
	GetMessage() *string
	SetRequestId(v string) *RegisterServersResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RegisterServersResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *RegisterServersResponseBody
	GetTaskId() *string
}

type RegisterServersResponseBody struct {
	// Response code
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
	// Request ID
	//
	// example:
	//
	// D76E741C-68B7-5281-8C5B-698AD06B0D89
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation succeeded
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// Task ID
	//
	// example:
	//
	// t-0001nlbcl4bynbb67x4w
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s RegisterServersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RegisterServersResponseBody) GoString() string {
	return s.String()
}

func (s *RegisterServersResponseBody) GetCode() *string {
	return s.Code
}

func (s *RegisterServersResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RegisterServersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RegisterServersResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RegisterServersResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *RegisterServersResponseBody) SetCode(v string) *RegisterServersResponseBody {
	s.Code = &v
	return s
}

func (s *RegisterServersResponseBody) SetMessage(v string) *RegisterServersResponseBody {
	s.Message = &v
	return s
}

func (s *RegisterServersResponseBody) SetRequestId(v string) *RegisterServersResponseBody {
	s.RequestId = &v
	return s
}

func (s *RegisterServersResponseBody) SetSuccess(v bool) *RegisterServersResponseBody {
	s.Success = &v
	return s
}

func (s *RegisterServersResponseBody) SetTaskId(v string) *RegisterServersResponseBody {
	s.TaskId = &v
	return s
}

func (s *RegisterServersResponseBody) Validate() error {
	return dara.Validate(s)
}
