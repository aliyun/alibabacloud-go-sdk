// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryAgentlessTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *RetryAgentlessTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskId(v string) *RetryAgentlessTaskRequest
	GetTaskId() *string
}

type RetryAgentlessTaskRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the task. You can call the [ListAgentlessTask](~~ListAgentlessTask~~) operation to obtain the task ID.
	//
	// example:
	//
	// 5347c7b6-c85c-4070-846a-3029e08e****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s RetryAgentlessTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s RetryAgentlessTaskRequest) GoString() string {
	return s.String()
}

func (s *RetryAgentlessTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RetryAgentlessTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *RetryAgentlessTaskRequest) SetResourceDirectoryAccountId(v int64) *RetryAgentlessTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RetryAgentlessTaskRequest) SetTaskId(v string) *RetryAgentlessTaskRequest {
	s.TaskId = &v
	return s
}

func (s *RetryAgentlessTaskRequest) Validate() error {
	return dara.Validate(s)
}
