// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerReversedRegisterResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *TriggerReversedRegisterResponseBody
	GetCode() *string
	SetMessage(v string) *TriggerReversedRegisterResponseBody
	GetMessage() *string
	SetRequestId(v string) *TriggerReversedRegisterResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TriggerReversedRegisterResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *TriggerReversedRegisterResponseBody
	GetTaskId() *string
}

type TriggerReversedRegisterResponseBody struct {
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
	// Request ID
	//
	// example:
	//
	// 1D39F0BE-B3F9-5AA9-AD49-BE8CD7B4BF7B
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
	// t-000fzufp79idzl6bniso
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s TriggerReversedRegisterResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TriggerReversedRegisterResponseBody) GoString() string {
	return s.String()
}

func (s *TriggerReversedRegisterResponseBody) GetCode() *string {
	return s.Code
}

func (s *TriggerReversedRegisterResponseBody) GetMessage() *string {
	return s.Message
}

func (s *TriggerReversedRegisterResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TriggerReversedRegisterResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TriggerReversedRegisterResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *TriggerReversedRegisterResponseBody) SetCode(v string) *TriggerReversedRegisterResponseBody {
	s.Code = &v
	return s
}

func (s *TriggerReversedRegisterResponseBody) SetMessage(v string) *TriggerReversedRegisterResponseBody {
	s.Message = &v
	return s
}

func (s *TriggerReversedRegisterResponseBody) SetRequestId(v string) *TriggerReversedRegisterResponseBody {
	s.RequestId = &v
	return s
}

func (s *TriggerReversedRegisterResponseBody) SetSuccess(v bool) *TriggerReversedRegisterResponseBody {
	s.Success = &v
	return s
}

func (s *TriggerReversedRegisterResponseBody) SetTaskId(v string) *TriggerReversedRegisterResponseBody {
	s.TaskId = &v
	return s
}

func (s *TriggerReversedRegisterResponseBody) Validate() error {
	return dara.Validate(s)
}
