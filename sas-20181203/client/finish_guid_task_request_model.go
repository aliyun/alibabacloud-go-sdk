// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFinishGuidTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *FinishGuidTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskTypeName(v string) *FinishGuidTaskRequest
	GetTaskTypeName() *string
}

type FinishGuidTaskRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the task type.
	//
	// This parameter is required.
	//
	// example:
	//
	// guide_sub_task_config_add_collection
	TaskTypeName *string `json:"TaskTypeName,omitempty" xml:"TaskTypeName,omitempty"`
}

func (s FinishGuidTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s FinishGuidTaskRequest) GoString() string {
	return s.String()
}

func (s *FinishGuidTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *FinishGuidTaskRequest) GetTaskTypeName() *string {
	return s.TaskTypeName
}

func (s *FinishGuidTaskRequest) SetResourceDirectoryAccountId(v int64) *FinishGuidTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *FinishGuidTaskRequest) SetTaskTypeName(v string) *FinishGuidTaskRequest {
	s.TaskTypeName = &v
	return s
}

func (s *FinishGuidTaskRequest) Validate() error {
	return dara.Validate(s)
}
