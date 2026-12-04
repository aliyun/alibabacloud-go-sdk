// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListServerGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListServerGroupsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListServerGroupsRequest
	GetNextToken() *string
	SetResourceGroupId(v string) *ListServerGroupsRequest
	GetResourceGroupId() *string
	SetServerGroupIds(v []*string) *ListServerGroupsRequest
	GetServerGroupIds() []*string
	SetServerGroupNames(v []*string) *ListServerGroupsRequest
	GetServerGroupNames() []*string
	SetServerGroupType(v string) *ListServerGroupsRequest
	GetServerGroupType() *string
	SetTag(v []*ListServerGroupsRequestTag) *ListServerGroupsRequest
	GetTag() []*ListServerGroupsRequestTag
	SetVpcId(v string) *ListServerGroupsRequest
	GetVpcId() *string
}

type ListServerGroupsRequest struct {
	// The maximum number of entries to return for a single request. Valid values: **1*	- to **100**. Default value: **20**.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to retrieve the next page of results. Valid values:
	//
	// - For the first request or when no subsequent request is required, leave this parameter empty.
	//
	// - For a subsequent request, set this parameter to the **NextToken*	- value returned from the previous API call.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXG****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The list of server group IDs.
	ServerGroupIds []*string `json:"ServerGroupIds,omitempty" xml:"ServerGroupIds,omitempty" type:"Repeated"`
	// The list of server group names. You can specify up to 10 server group names.
	ServerGroupNames []*string `json:"ServerGroupNames,omitempty" xml:"ServerGroupNames,omitempty" type:"Repeated"`
	// The server group type. Valid values:
	//
	// - **Instance**: the server type, which includes ECS, ENI, and ECI instances.
	//
	// - **Ip**: the IP address type.
	//
	// - **Fc**: the Function Compute type.
	//
	// - If you leave this parameter empty, all types are queried.
	//
	// example:
	//
	// Instance
	ServerGroupType *string `json:"ServerGroupType,omitempty" xml:"ServerGroupType,omitempty"`
	// The list of tags that are added to the server group. You can specify up to 10 tags in a single request.
	//
	// example:
	//
	// Instance
	Tag []*ListServerGroupsRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The VPC-connected instance ID.
	//
	// example:
	//
	// vpc-bp15zckdt37pq72zv****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListServerGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsRequest) GoString() string {
	return s.String()
}

func (s *ListServerGroupsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListServerGroupsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListServerGroupsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListServerGroupsRequest) GetServerGroupIds() []*string {
	return s.ServerGroupIds
}

func (s *ListServerGroupsRequest) GetServerGroupNames() []*string {
	return s.ServerGroupNames
}

func (s *ListServerGroupsRequest) GetServerGroupType() *string {
	return s.ServerGroupType
}

func (s *ListServerGroupsRequest) GetTag() []*ListServerGroupsRequestTag {
	return s.Tag
}

func (s *ListServerGroupsRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *ListServerGroupsRequest) SetMaxResults(v int32) *ListServerGroupsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListServerGroupsRequest) SetNextToken(v string) *ListServerGroupsRequest {
	s.NextToken = &v
	return s
}

func (s *ListServerGroupsRequest) SetResourceGroupId(v string) *ListServerGroupsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListServerGroupsRequest) SetServerGroupIds(v []*string) *ListServerGroupsRequest {
	s.ServerGroupIds = v
	return s
}

func (s *ListServerGroupsRequest) SetServerGroupNames(v []*string) *ListServerGroupsRequest {
	s.ServerGroupNames = v
	return s
}

func (s *ListServerGroupsRequest) SetServerGroupType(v string) *ListServerGroupsRequest {
	s.ServerGroupType = &v
	return s
}

func (s *ListServerGroupsRequest) SetTag(v []*ListServerGroupsRequestTag) *ListServerGroupsRequest {
	s.Tag = v
	return s
}

func (s *ListServerGroupsRequest) SetVpcId(v string) *ListServerGroupsRequest {
	s.VpcId = &v
	return s
}

func (s *ListServerGroupsRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListServerGroupsRequestTag struct {
	// The tag key. You can specify up to 10 tag keys.
	//
	// The key can be up to 64 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// Test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. You can specify up to 10 tag values.
	//
	// The value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// Test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListServerGroupsRequestTag) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsRequestTag) GoString() string {
	return s.String()
}

func (s *ListServerGroupsRequestTag) GetKey() *string {
	return s.Key
}

func (s *ListServerGroupsRequestTag) GetValue() *string {
	return s.Value
}

func (s *ListServerGroupsRequestTag) SetKey(v string) *ListServerGroupsRequestTag {
	s.Key = &v
	return s
}

func (s *ListServerGroupsRequestTag) SetValue(v string) *ListServerGroupsRequestTag {
	s.Value = &v
	return s
}

func (s *ListServerGroupsRequestTag) Validate() error {
	return dara.Validate(s)
}
