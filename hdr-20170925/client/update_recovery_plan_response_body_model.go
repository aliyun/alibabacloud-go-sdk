// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateRecoveryPlanResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateRecoveryPlanResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateRecoveryPlanResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateRecoveryPlanResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateRecoveryPlanResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *UpdateRecoveryPlanResponseBody
	GetTaskId() *string
}

type UpdateRecoveryPlanResponseBody struct {
	// The return code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F1B86896-AB3E-5861-9E33-10486F056BB3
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
	// t-000ir69ra7neqp2p4qdv
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UpdateRecoveryPlanResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateRecoveryPlanResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateRecoveryPlanResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateRecoveryPlanResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateRecoveryPlanResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateRecoveryPlanResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateRecoveryPlanResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *UpdateRecoveryPlanResponseBody) SetCode(v string) *UpdateRecoveryPlanResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateRecoveryPlanResponseBody) SetMessage(v string) *UpdateRecoveryPlanResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateRecoveryPlanResponseBody) SetRequestId(v string) *UpdateRecoveryPlanResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateRecoveryPlanResponseBody) SetSuccess(v bool) *UpdateRecoveryPlanResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateRecoveryPlanResponseBody) SetTaskId(v string) *UpdateRecoveryPlanResponseBody {
	s.TaskId = &v
	return s
}

func (s *UpdateRecoveryPlanResponseBody) Validate() error {
	return dara.Validate(s)
}
