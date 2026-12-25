// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveSharesFromExpressSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RemoveSharesFromExpressSyncResponseBody
	GetCode() *string
	SetMessage(v string) *RemoveSharesFromExpressSyncResponseBody
	GetMessage() *string
	SetRequestId(v string) *RemoveSharesFromExpressSyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RemoveSharesFromExpressSyncResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *RemoveSharesFromExpressSyncResponseBody
	GetTaskId() *string
}

type RemoveSharesFromExpressSyncResponseBody struct {
	// The status code. A status code of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 1EDBC004-6B1C-4511-ACF5-0B4875BA3B22
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the task.
	//
	// example:
	//
	// t-0001xv7je357xr6ql***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s RemoveSharesFromExpressSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveSharesFromExpressSyncResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveSharesFromExpressSyncResponseBody) GetCode() *string {
	return s.Code
}

func (s *RemoveSharesFromExpressSyncResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RemoveSharesFromExpressSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveSharesFromExpressSyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RemoveSharesFromExpressSyncResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *RemoveSharesFromExpressSyncResponseBody) SetCode(v string) *RemoveSharesFromExpressSyncResponseBody {
	s.Code = &v
	return s
}

func (s *RemoveSharesFromExpressSyncResponseBody) SetMessage(v string) *RemoveSharesFromExpressSyncResponseBody {
	s.Message = &v
	return s
}

func (s *RemoveSharesFromExpressSyncResponseBody) SetRequestId(v string) *RemoveSharesFromExpressSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveSharesFromExpressSyncResponseBody) SetSuccess(v bool) *RemoveSharesFromExpressSyncResponseBody {
	s.Success = &v
	return s
}

func (s *RemoveSharesFromExpressSyncResponseBody) SetTaskId(v string) *RemoveSharesFromExpressSyncResponseBody {
	s.TaskId = &v
	return s
}

func (s *RemoveSharesFromExpressSyncResponseBody) Validate() error {
	return dara.Validate(s)
}
