// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRecoveryPlanResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteRecoveryPlanResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteRecoveryPlanResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteRecoveryPlanResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteRecoveryPlanResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DeleteRecoveryPlanResponseBody
	GetTaskId() *string
}

type DeleteRecoveryPlanResponseBody struct {
	// The return code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 36C9E5CF-D575-5074-9A3E-79251448D708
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
	// t-0006ezqwy1swxqgcrfvx
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DeleteRecoveryPlanResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteRecoveryPlanResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteRecoveryPlanResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteRecoveryPlanResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteRecoveryPlanResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteRecoveryPlanResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteRecoveryPlanResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DeleteRecoveryPlanResponseBody) SetCode(v string) *DeleteRecoveryPlanResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteRecoveryPlanResponseBody) SetMessage(v string) *DeleteRecoveryPlanResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteRecoveryPlanResponseBody) SetRequestId(v string) *DeleteRecoveryPlanResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteRecoveryPlanResponseBody) SetSuccess(v bool) *DeleteRecoveryPlanResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteRecoveryPlanResponseBody) SetTaskId(v string) *DeleteRecoveryPlanResponseBody {
	s.TaskId = &v
	return s
}

func (s *DeleteRecoveryPlanResponseBody) Validate() error {
	return dara.Validate(s)
}
