// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartVirusScanTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *StartVirusScanTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetTargetInfo(v string) *StartVirusScanTaskRequest
	GetTargetInfo() *string
}

type StartVirusScanTaskRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The assets on which to execute the virus scan. You can select servers or server groups to scan for viruses. This parameter is represented as a character string format converted from a JSON array and contains the following fields:
	//
	// - **type**: The Asset Type on which to execute the virus scan. Valid values:
	//
	//     - **groupId**: server group.
	//
	//     - **uuid**: server.
	//
	// - **name**: The name of the server or server group.
	//
	// - **target**: The asset on which to execute the virus scan. Valid values:
	//
	//     - If **type*	- is set to **groupId**, set this field to the ID of the server group. You can invoke the [DescribeAllGroups](~~DescribeAllGroups~~) operation to obtain the server group ID.
	//
	//     - If **type*	- is set to **uuid**, set this field to the UUID of the server. You can invoke the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain the server UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"type":"uuid","name":"Host001","target":"503201a7-14c6-4280-801b-1169ed42****"}]
	TargetInfo *string `json:"TargetInfo,omitempty" xml:"TargetInfo,omitempty"`
}

func (s StartVirusScanTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s StartVirusScanTaskRequest) GoString() string {
	return s.String()
}

func (s *StartVirusScanTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *StartVirusScanTaskRequest) GetTargetInfo() *string {
	return s.TargetInfo
}

func (s *StartVirusScanTaskRequest) SetResourceDirectoryAccountId(v int64) *StartVirusScanTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *StartVirusScanTaskRequest) SetTargetInfo(v string) *StartVirusScanTaskRequest {
	s.TargetInfo = &v
	return s
}

func (s *StartVirusScanTaskRequest) Validate() error {
	return dara.Validate(s)
}
