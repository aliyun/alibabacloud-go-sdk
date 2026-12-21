// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUnfinishedOnceTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTarget(v string) *ListUnfinishedOnceTaskRequest
	GetTarget() *string
	SetTaskType(v string) *ListUnfinishedOnceTaskRequest
	GetTaskType() *string
}

type ListUnfinishedOnceTaskRequest struct {
	// The value of the target object.
	//
	// - If TaskType is set to IMAGE_SCAN, you must provide the image digest.
	//
	// - If TaskType is set to ASSETS_COLLECTION, you must provide the machine UUID.
	//
	// If this parameter is not provided in the preceding scenarios, the service returns an HTTP 400 error with the error code -101.
	//
	// example:
	//
	// 4fe8e1cd-3c37-4851-b9de-124da32c****
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The task type. Valid values:
	//
	// - **ASSETS_COLLECTION**: Asset collection task.
	//
	// - **IMAGE_SCAN**: Image scan task.
	//
	// This parameter is required.
	//
	// example:
	//
	// IMAGE_SCAN
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s ListUnfinishedOnceTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUnfinishedOnceTaskRequest) GoString() string {
	return s.String()
}

func (s *ListUnfinishedOnceTaskRequest) GetTarget() *string {
	return s.Target
}

func (s *ListUnfinishedOnceTaskRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *ListUnfinishedOnceTaskRequest) SetTarget(v string) *ListUnfinishedOnceTaskRequest {
	s.Target = &v
	return s
}

func (s *ListUnfinishedOnceTaskRequest) SetTaskType(v string) *ListUnfinishedOnceTaskRequest {
	s.TaskType = &v
	return s
}

func (s *ListUnfinishedOnceTaskRequest) Validate() error {
	return dara.Validate(s)
}
