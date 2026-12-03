// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFailbackResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *FailbackResponseBody
	GetCode() *string
	SetMessage(v string) *FailbackResponseBody
	GetMessage() *string
	SetRequestId(v string) *FailbackResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *FailbackResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *FailbackResponseBody
	GetTaskId() *string
}

type FailbackResponseBody struct {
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
	// Request ID.
	//
	// example:
	//
	// 56CF7F68-C07B-5BE2-BE82-09D8E9719076
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request succeeded.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// Task ID.
	//
	// example:
	//
	// t-0004ka624vrza82g46ne
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s FailbackResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FailbackResponseBody) GoString() string {
	return s.String()
}

func (s *FailbackResponseBody) GetCode() *string {
	return s.Code
}

func (s *FailbackResponseBody) GetMessage() *string {
	return s.Message
}

func (s *FailbackResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FailbackResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *FailbackResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *FailbackResponseBody) SetCode(v string) *FailbackResponseBody {
	s.Code = &v
	return s
}

func (s *FailbackResponseBody) SetMessage(v string) *FailbackResponseBody {
	s.Message = &v
	return s
}

func (s *FailbackResponseBody) SetRequestId(v string) *FailbackResponseBody {
	s.RequestId = &v
	return s
}

func (s *FailbackResponseBody) SetSuccess(v bool) *FailbackResponseBody {
	s.Success = &v
	return s
}

func (s *FailbackResponseBody) SetTaskId(v string) *FailbackResponseBody {
	s.TaskId = &v
	return s
}

func (s *FailbackResponseBody) Validate() error {
	return dara.Validate(s)
}
