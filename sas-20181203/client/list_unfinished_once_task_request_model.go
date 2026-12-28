// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUnfinishedOnceTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListUnfinishedOnceTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetTarget(v string) *ListUnfinishedOnceTaskRequest
	GetTarget() *string
	SetTaskType(v string) *ListUnfinishedOnceTaskRequest
	GetTaskType() *string
}

type ListUnfinishedOnceTaskRequest struct {
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The value of the target object. This parameter is required for all TaskType values. If this parameter is not provided, the service returns HTTP 400 with the error code -101 (ILLEGAL_PARAM). The semantics of the value vary based on TaskType:
	//
	// - If TaskType is set to IMAGE_SCAN, provide the image digest.
	//
	// - If TaskType is set to ASSETS_COLLECTION, provide the machine UUID.
	//
	// example:
	//
	// 4fe8e1cd-3c37-4851-b9de-124da32c****
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The task type. Valid values:
	//
	// - **ASSETS_COLLECTION**: asset collection task
	//
	// - **IMAGE_SCAN**: image scan task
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

func (s *ListUnfinishedOnceTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListUnfinishedOnceTaskRequest) GetTarget() *string {
	return s.Target
}

func (s *ListUnfinishedOnceTaskRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *ListUnfinishedOnceTaskRequest) SetResourceDirectoryAccountId(v int64) *ListUnfinishedOnceTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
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
