// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOrUpdateAssetGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v int64) *CreateOrUpdateAssetGroupRequest
	GetGroupId() *int64
	SetGroupName(v string) *CreateOrUpdateAssetGroupRequest
	GetGroupName() *string
	SetResourceDirectoryAccountId(v int64) *CreateOrUpdateAssetGroupRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v string) *CreateOrUpdateAssetGroupRequest
	GetUuids() *string
}

type CreateOrUpdateAssetGroupRequest struct {
	// The ID of the server group for which you want to modify the server list.
	//
	// > When you modify the relationship between an asset and an asset group, you must specify the ID of the asset group to be modified. You can call the [DescribeAllGroups](~~DescribeAllGroups~~) operation to retrieve the ID. If you do not specify this parameter, this operation creates a new asset group.
	//
	// example:
	//
	// 55426
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The name of the server group for which you want to create or modify the server list.
	//
	// > When you modify the relationship between a server and a server group, you must specify the name of the server group to be modified. You can invoke the [DescribeAllGroups](~~DescribeAllGroups~~) operation to retrieve the name. If the GroupId request parameter is not specified, this operation creates a new asset group, and you must specify this parameter.
	//
	// example:
	//
	// test
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUIDs of the servers in the server group to be created or modified. Separate multiple UUIDs with commas (,).
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to retrieve the UUIDs of the servers.
	//
	// example:
	//
	// aq12-***,s23***
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s CreateOrUpdateAssetGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOrUpdateAssetGroupRequest) GoString() string {
	return s.String()
}

func (s *CreateOrUpdateAssetGroupRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *CreateOrUpdateAssetGroupRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *CreateOrUpdateAssetGroupRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateOrUpdateAssetGroupRequest) GetUuids() *string {
	return s.Uuids
}

func (s *CreateOrUpdateAssetGroupRequest) SetGroupId(v int64) *CreateOrUpdateAssetGroupRequest {
	s.GroupId = &v
	return s
}

func (s *CreateOrUpdateAssetGroupRequest) SetGroupName(v string) *CreateOrUpdateAssetGroupRequest {
	s.GroupName = &v
	return s
}

func (s *CreateOrUpdateAssetGroupRequest) SetResourceDirectoryAccountId(v int64) *CreateOrUpdateAssetGroupRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateOrUpdateAssetGroupRequest) SetUuids(v string) *CreateOrUpdateAssetGroupRequest {
	s.Uuids = &v
	return s
}

func (s *CreateOrUpdateAssetGroupRequest) Validate() error {
	return dara.Validate(s)
}
