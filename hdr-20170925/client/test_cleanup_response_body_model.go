// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestCleanupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *TestCleanupResponseBody
	GetCode() *string
	SetMessage(v string) *TestCleanupResponseBody
	GetMessage() *string
	SetRequestId(v string) *TestCleanupResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TestCleanupResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *TestCleanupResponseBody
	GetTaskId() *string
}

type TestCleanupResponseBody struct {
	// Error code
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Request ID
	//
	// example:
	//
	// 531E3DB9-3ED6-5F06-A09A-721F279CB64B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Is the operation successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// Task ID.
	//
	// example:
	//
	// t-000bzkmmlwh6tpzhitdz
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s TestCleanupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TestCleanupResponseBody) GoString() string {
	return s.String()
}

func (s *TestCleanupResponseBody) GetCode() *string {
	return s.Code
}

func (s *TestCleanupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *TestCleanupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TestCleanupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TestCleanupResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *TestCleanupResponseBody) SetCode(v string) *TestCleanupResponseBody {
	s.Code = &v
	return s
}

func (s *TestCleanupResponseBody) SetMessage(v string) *TestCleanupResponseBody {
	s.Message = &v
	return s
}

func (s *TestCleanupResponseBody) SetRequestId(v string) *TestCleanupResponseBody {
	s.RequestId = &v
	return s
}

func (s *TestCleanupResponseBody) SetSuccess(v bool) *TestCleanupResponseBody {
	s.Success = &v
	return s
}

func (s *TestCleanupResponseBody) SetTaskId(v string) *TestCleanupResponseBody {
	s.TaskId = &v
	return s
}

func (s *TestCleanupResponseBody) Validate() error {
	return dara.Validate(s)
}
