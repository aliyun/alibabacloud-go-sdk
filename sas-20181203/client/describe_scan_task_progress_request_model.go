// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeScanTaskProgressRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeScanTaskProgressRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskId(v int64) *DescribeScanTaskProgressRequest
	GetTaskId() *int64
}

type DescribeScanTaskProgressRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the virus scan task.
	//
	// > You can call the [StartVirusScanTask](~~StartVirusScanTask~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 282832
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DescribeScanTaskProgressRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeScanTaskProgressRequest) GoString() string {
	return s.String()
}

func (s *DescribeScanTaskProgressRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeScanTaskProgressRequest) GetTaskId() *int64 {
	return s.TaskId
}

func (s *DescribeScanTaskProgressRequest) SetResourceDirectoryAccountId(v int64) *DescribeScanTaskProgressRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeScanTaskProgressRequest) SetTaskId(v int64) *DescribeScanTaskProgressRequest {
	s.TaskId = &v
	return s
}

func (s *DescribeScanTaskProgressRequest) Validate() error {
	return dara.Validate(s)
}
