// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelEmbodiedOperatorTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCancelRequested(v bool) *CancelEmbodiedOperatorTaskResponseBody
	GetCancelRequested() *bool
	SetRequestId(v string) *CancelEmbodiedOperatorTaskResponseBody
	GetRequestId() *string
	SetState(v string) *CancelEmbodiedOperatorTaskResponseBody
	GetState() *string
	SetSuccess(v bool) *CancelEmbodiedOperatorTaskResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *CancelEmbodiedOperatorTaskResponseBody
	GetTaskId() *string
}

type CancelEmbodiedOperatorTaskResponseBody struct {
	// Indicates whether the cancellation request is accepted. A value of `true` does not mean that the remote execution has stopped.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	CancelRequested *bool `json:"CancelRequested,omitempty" xml:"CancelRequested,omitempty"`
	// The request ID, used for Tracing Analysis and troubleshooting.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The current execution status of the task. Valid values: `accepted`, `submitting`, `queued`, `running`, `cancelling`, `succeeded`, `failed`, `cancelled`, and `unknown`.
	//
	// This parameter is required.
	//
	// example:
	//
	// cancelling
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// Indicates whether the operation is successful. A successful response returns `true`, which only indicates that the cancellation request is accepted. If the operation fails, an error response is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The unique identifier of the task. The format is `opt_` followed by 32 lowercase hexadecimal characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// opt_0123456789abcdef0123456789abcdef
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CancelEmbodiedOperatorTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelEmbodiedOperatorTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CancelEmbodiedOperatorTaskResponseBody) GetCancelRequested() *bool {
	return s.CancelRequested
}

func (s *CancelEmbodiedOperatorTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelEmbodiedOperatorTaskResponseBody) GetState() *string {
	return s.State
}

func (s *CancelEmbodiedOperatorTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CancelEmbodiedOperatorTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CancelEmbodiedOperatorTaskResponseBody) SetCancelRequested(v bool) *CancelEmbodiedOperatorTaskResponseBody {
	s.CancelRequested = &v
	return s
}

func (s *CancelEmbodiedOperatorTaskResponseBody) SetRequestId(v string) *CancelEmbodiedOperatorTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelEmbodiedOperatorTaskResponseBody) SetState(v string) *CancelEmbodiedOperatorTaskResponseBody {
	s.State = &v
	return s
}

func (s *CancelEmbodiedOperatorTaskResponseBody) SetSuccess(v bool) *CancelEmbodiedOperatorTaskResponseBody {
	s.Success = &v
	return s
}

func (s *CancelEmbodiedOperatorTaskResponseBody) SetTaskId(v string) *CancelEmbodiedOperatorTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *CancelEmbodiedOperatorTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
