// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitEmbodiedOperatorTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *SubmitEmbodiedOperatorTaskResponseBody
	GetCreatedAt() *int64
	SetOperatorId(v string) *SubmitEmbodiedOperatorTaskResponseBody
	GetOperatorId() *string
	SetRequestId(v string) *SubmitEmbodiedOperatorTaskResponseBody
	GetRequestId() *string
	SetResolvedVersion(v string) *SubmitEmbodiedOperatorTaskResponseBody
	GetResolvedVersion() *string
	SetState(v string) *SubmitEmbodiedOperatorTaskResponseBody
	GetState() *string
	SetSuccess(v bool) *SubmitEmbodiedOperatorTaskResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *SubmitEmbodiedOperatorTaskResponseBody
	GetTaskId() *string
}

type SubmitEmbodiedOperatorTaskResponseBody struct {
	// The acceptance time of the task. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1797590000000
	CreatedAt *int64 `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The unique identifier of the operator used by the task.
	//
	// This parameter is required.
	//
	// example:
	//
	// embodied_precheck_mc
	OperatorId *string `json:"OperatorId,omitempty" xml:"OperatorId,omitempty"`
	// The request ID, which is used for Tracing Analysis and troubleshooting.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The operator version fixed upon acceptance.
	//
	// This parameter is required.
	//
	// example:
	//
	// v1.0.0
	ResolvedVersion *string `json:"ResolvedVersion,omitempty" xml:"ResolvedVersion,omitempty"`
	// The current execution status of the task. Valid values: `accepted`, `submitting`, `queued`, `running`, `cancelling`, `succeeded`, `failed`, `cancelled`, and `unknown`.
	//
	// This parameter is required.
	//
	// example:
	//
	// accepted
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// Indicates whether the operation is successful. A success response returns `true`, which only indicates successful acceptance and does not mean that remote execution is complete. An error response is returned upon failure.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The unique identifier of the created task. The format is `opt_` followed by 32 lowercase hexadecimal characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// opt_0123456789abcdef0123456789abcdef
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s SubmitEmbodiedOperatorTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitEmbodiedOperatorTaskResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) GetOperatorId() *string {
	return s.OperatorId
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) GetResolvedVersion() *string {
	return s.ResolvedVersion
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) GetState() *string {
	return s.State
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) SetCreatedAt(v int64) *SubmitEmbodiedOperatorTaskResponseBody {
	s.CreatedAt = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) SetOperatorId(v string) *SubmitEmbodiedOperatorTaskResponseBody {
	s.OperatorId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) SetRequestId(v string) *SubmitEmbodiedOperatorTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) SetResolvedVersion(v string) *SubmitEmbodiedOperatorTaskResponseBody {
	s.ResolvedVersion = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) SetState(v string) *SubmitEmbodiedOperatorTaskResponseBody {
	s.State = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) SetSuccess(v bool) *SubmitEmbodiedOperatorTaskResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) SetTaskId(v string) *SubmitEmbodiedOperatorTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
