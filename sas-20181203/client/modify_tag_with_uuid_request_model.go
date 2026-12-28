// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyTagWithUuidRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMachineTypes(v string) *ModifyTagWithUuidRequest
	GetMachineTypes() *string
	SetResourceDirectoryAccountId(v int64) *ModifyTagWithUuidRequest
	GetResourceDirectoryAccountId() *int64
	SetTagId(v string) *ModifyTagWithUuidRequest
	GetTagId() *string
	SetTagList(v string) *ModifyTagWithUuidRequest
	GetTagList() *string
	SetTarget(v string) *ModifyTagWithUuidRequest
	GetTarget() *string
	SetUuidList(v string) *ModifyTagWithUuidRequest
	GetUuidList() *string
}

type ModifyTagWithUuidRequest struct {
	// The type of the asset to be modified. Valid values:
	//
	// - **ecs**: servers, including Alibaba Cloud and non-Alibaba Cloud servers.
	//
	// - **cloud_product**: cloud services.
	//
	// > If you do not specify this parameter, the default asset type is **ecs**.
	//
	// example:
	//
	// ecs
	MachineTypes *string `json:"MachineTypes,omitempty" xml:"MachineTypes,omitempty"`
	// The ID of the member account (Alibaba Cloud account) in the resource folder.
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the tag to be modified.
	//
	// > You can call the [DescribeGroupedTags](~~DescribeGroupedTags~~) operation to query the ID of the asset tag.
	//
	// example:
	//
	// 3897941
	TagId *string `json:"TagId,omitempty" xml:"TagId,omitempty"`
	// The list of names of the tags to be modified. Separate multiple tag names with commas (,).
	//
	// > You can call the [DescribeGroupedTags](~~DescribeGroupedTags~~) operation to query the list of names of the asset tags.
	//
	// This parameter is required.
	//
	// example:
	//
	// ac,ad
	TagList *string `json:"TagList,omitempty" xml:"TagList,omitempty"`
	// The configuration information of the servers for host asset tag management. This parameter is in JSON format and includes the following fields:
	//
	// - **Target**: the UUID of the server to be added or removed.
	//
	// - **targetType**: the add mode for effective assets. Valid values:
	//
	//     - **uuid**: Add by single server.
	//
	//     - **groupId**: Add by server group.
	//
	// - **flag**: the specific operation on the asset. Valid values:
	//
	//     - **del**: Remove the server from the rule.
	//
	//     - **add**: Add the server to the rule.
	//
	// example:
	//
	// [{"target":"inet-7c676676-06fa-432e-90fb-b802e5d6****","targetType":"uuid","flag":"add"}]
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The list of UUIDs of the asset instances under the tag to be modified. Separate multiple UUIDs with commas (,).
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to query the list of UUIDs of the asset instances under the asset tag. If this parameter is left empty, all asset instances under the tag specified by the **TagList*	- parameter are cleared.
	//
	// example:
	//
	// e2737dc3-78f4-4653-a986-dc5fad4b****,c189f0e3-df22-42d5-a73d-02c05667****
	UuidList *string `json:"UuidList,omitempty" xml:"UuidList,omitempty"`
}

func (s ModifyTagWithUuidRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyTagWithUuidRequest) GoString() string {
	return s.String()
}

func (s *ModifyTagWithUuidRequest) GetMachineTypes() *string {
	return s.MachineTypes
}

func (s *ModifyTagWithUuidRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyTagWithUuidRequest) GetTagId() *string {
	return s.TagId
}

func (s *ModifyTagWithUuidRequest) GetTagList() *string {
	return s.TagList
}

func (s *ModifyTagWithUuidRequest) GetTarget() *string {
	return s.Target
}

func (s *ModifyTagWithUuidRequest) GetUuidList() *string {
	return s.UuidList
}

func (s *ModifyTagWithUuidRequest) SetMachineTypes(v string) *ModifyTagWithUuidRequest {
	s.MachineTypes = &v
	return s
}

func (s *ModifyTagWithUuidRequest) SetResourceDirectoryAccountId(v int64) *ModifyTagWithUuidRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyTagWithUuidRequest) SetTagId(v string) *ModifyTagWithUuidRequest {
	s.TagId = &v
	return s
}

func (s *ModifyTagWithUuidRequest) SetTagList(v string) *ModifyTagWithUuidRequest {
	s.TagList = &v
	return s
}

func (s *ModifyTagWithUuidRequest) SetTarget(v string) *ModifyTagWithUuidRequest {
	s.Target = &v
	return s
}

func (s *ModifyTagWithUuidRequest) SetUuidList(v string) *ModifyTagWithUuidRequest {
	s.UuidList = &v
	return s
}

func (s *ModifyTagWithUuidRequest) Validate() error {
	return dara.Validate(s)
}
