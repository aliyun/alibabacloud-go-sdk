// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeRecoveryPointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ChangeRecoveryPointResponseBody
	GetCode() *string
	SetMessage(v string) *ChangeRecoveryPointResponseBody
	GetMessage() *string
	SetRequestId(v string) *ChangeRecoveryPointResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ChangeRecoveryPointResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *ChangeRecoveryPointResponseBody
	GetTaskId() *string
}

type ChangeRecoveryPointResponseBody struct {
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
	// BBCC4082-98DF-5804-96C6-0E74C37C5867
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

func (s ChangeRecoveryPointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ChangeRecoveryPointResponseBody) GoString() string {
	return s.String()
}

func (s *ChangeRecoveryPointResponseBody) GetCode() *string {
	return s.Code
}

func (s *ChangeRecoveryPointResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ChangeRecoveryPointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ChangeRecoveryPointResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ChangeRecoveryPointResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *ChangeRecoveryPointResponseBody) SetCode(v string) *ChangeRecoveryPointResponseBody {
	s.Code = &v
	return s
}

func (s *ChangeRecoveryPointResponseBody) SetMessage(v string) *ChangeRecoveryPointResponseBody {
	s.Message = &v
	return s
}

func (s *ChangeRecoveryPointResponseBody) SetRequestId(v string) *ChangeRecoveryPointResponseBody {
	s.RequestId = &v
	return s
}

func (s *ChangeRecoveryPointResponseBody) SetSuccess(v bool) *ChangeRecoveryPointResponseBody {
	s.Success = &v
	return s
}

func (s *ChangeRecoveryPointResponseBody) SetTaskId(v string) *ChangeRecoveryPointResponseBody {
	s.TaskId = &v
	return s
}

func (s *ChangeRecoveryPointResponseBody) Validate() error {
	return dara.Validate(s)
}
