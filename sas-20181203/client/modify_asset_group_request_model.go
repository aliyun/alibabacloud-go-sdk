// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAssetGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v int64) *ModifyAssetGroupRequest
	GetGroupId() *int64
	SetResourceDirectoryAccountId(v int64) *ModifyAssetGroupRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *ModifyAssetGroupRequest
	GetSourceIp() *string
	SetUuids(v string) *ModifyAssetGroupRequest
	GetUuids() *string
}

type ModifyAssetGroupRequest struct {
	// The ID of the new group for the servers.
	//
	// > You can call the [DescribeAllGroups](~~DescribeAllGroups~~) operation to obtain the group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9586199
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 10.12.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The UUIDs of the servers whose group you want to change. Separate multiple UUIDs with commas (,).
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain the UUIDs of the servers.
	//
	// This parameter is required.
	//
	// example:
	//
	// 076a446d-df7d-424c-bdc5-bb5dc7f1****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s ModifyAssetGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAssetGroupRequest) GoString() string {
	return s.String()
}

func (s *ModifyAssetGroupRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *ModifyAssetGroupRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyAssetGroupRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ModifyAssetGroupRequest) GetUuids() *string {
	return s.Uuids
}

func (s *ModifyAssetGroupRequest) SetGroupId(v int64) *ModifyAssetGroupRequest {
	s.GroupId = &v
	return s
}

func (s *ModifyAssetGroupRequest) SetResourceDirectoryAccountId(v int64) *ModifyAssetGroupRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyAssetGroupRequest) SetSourceIp(v string) *ModifyAssetGroupRequest {
	s.SourceIp = &v
	return s
}

func (s *ModifyAssetGroupRequest) SetUuids(v string) *ModifyAssetGroupRequest {
	s.Uuids = &v
	return s
}

func (s *ModifyAssetGroupRequest) Validate() error {
	return dara.Validate(s)
}
