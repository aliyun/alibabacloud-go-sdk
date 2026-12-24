// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelOnceTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *CancelOnceTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskId(v string) *CancelOnceTaskRequest
	GetTaskId() *string
}

type CancelOnceTaskRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the task to terminate. You can call the [GenerateOnceTask](~~GenerateOnceTask~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// ec9c0d88f36cc27765a98c554ee2****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CancelOnceTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelOnceTaskRequest) GoString() string {
	return s.String()
}

func (s *CancelOnceTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CancelOnceTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *CancelOnceTaskRequest) SetResourceDirectoryAccountId(v int64) *CancelOnceTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CancelOnceTaskRequest) SetTaskId(v string) *CancelOnceTaskRequest {
	s.TaskId = &v
	return s
}

func (s *CancelOnceTaskRequest) Validate() error {
	return dara.Validate(s)
}
