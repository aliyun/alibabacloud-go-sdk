// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEmbodiedOperatorTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTaskId(v string) *GetEmbodiedOperatorTaskRequest
	GetTaskId() *string
}

type GetEmbodiedOperatorTaskRequest struct {
	// The unique identifier of the task. The format is `opt_` followed by 32 lowercase hexadecimal characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// opt_0123456789abcdef0123456789abcdef
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetEmbodiedOperatorTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEmbodiedOperatorTaskRequest) GoString() string {
	return s.String()
}

func (s *GetEmbodiedOperatorTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetEmbodiedOperatorTaskRequest) SetTaskId(v string) *GetEmbodiedOperatorTaskRequest {
	s.TaskId = &v
	return s
}

func (s *GetEmbodiedOperatorTaskRequest) Validate() error {
	return dara.Validate(s)
}
