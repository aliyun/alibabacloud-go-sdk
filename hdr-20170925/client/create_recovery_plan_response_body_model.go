// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRecoveryPlanResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateRecoveryPlanResponseBody
	GetCode() *string
	SetMessage(v string) *CreateRecoveryPlanResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateRecoveryPlanResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateRecoveryPlanResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *CreateRecoveryPlanResponseBody
	GetTaskId() *string
}

type CreateRecoveryPlanResponseBody struct {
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
	// FEC3D491-15BB-5C8F-902E-773794FF1B29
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
	// t-00055g8sxr0ys0g99n83
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CreateRecoveryPlanResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateRecoveryPlanResponseBody) GoString() string {
	return s.String()
}

func (s *CreateRecoveryPlanResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateRecoveryPlanResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateRecoveryPlanResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateRecoveryPlanResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateRecoveryPlanResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateRecoveryPlanResponseBody) SetCode(v string) *CreateRecoveryPlanResponseBody {
	s.Code = &v
	return s
}

func (s *CreateRecoveryPlanResponseBody) SetMessage(v string) *CreateRecoveryPlanResponseBody {
	s.Message = &v
	return s
}

func (s *CreateRecoveryPlanResponseBody) SetRequestId(v string) *CreateRecoveryPlanResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateRecoveryPlanResponseBody) SetSuccess(v bool) *CreateRecoveryPlanResponseBody {
	s.Success = &v
	return s
}

func (s *CreateRecoveryPlanResponseBody) SetTaskId(v string) *CreateRecoveryPlanResponseBody {
	s.TaskId = &v
	return s
}

func (s *CreateRecoveryPlanResponseBody) Validate() error {
	return dara.Validate(s)
}
