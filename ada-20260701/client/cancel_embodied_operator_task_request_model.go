// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelEmbodiedOperatorTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTaskId(v string) *CancelEmbodiedOperatorTaskRequest
	GetTaskId() *string
}

type CancelEmbodiedOperatorTaskRequest struct {
	// The unique identifier of the task to be canceled under the current tenant. The format is `opt_` followed by 32 lowercase hexadecimal characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// opt_0123456789abcdef0123456789abcdef
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CancelEmbodiedOperatorTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelEmbodiedOperatorTaskRequest) GoString() string {
	return s.String()
}

func (s *CancelEmbodiedOperatorTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *CancelEmbodiedOperatorTaskRequest) SetTaskId(v string) *CancelEmbodiedOperatorTaskRequest {
	s.TaskId = &v
	return s
}

func (s *CancelEmbodiedOperatorTaskRequest) Validate() error {
	return dara.Validate(s)
}
