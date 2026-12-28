// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVirusScanConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetVirusScanConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskType(v string) *GetVirusScanConfigRequest
	GetTaskType() *string
}

type GetVirusScanConfigRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The task type. Valid values:
	//
	// - **VIRUS_VUL_SCHEDULE_SCAN**: Virus scan.
	//
	// example:
	//
	// VIRUS_VUL_SCHEDULE_SCAN
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s GetVirusScanConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVirusScanConfigRequest) GoString() string {
	return s.String()
}

func (s *GetVirusScanConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetVirusScanConfigRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *GetVirusScanConfigRequest) SetResourceDirectoryAccountId(v int64) *GetVirusScanConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetVirusScanConfigRequest) SetTaskType(v string) *GetVirusScanConfigRequest {
	s.TaskType = &v
	return s
}

func (s *GetVirusScanConfigRequest) Validate() error {
	return dara.Validate(s)
}
