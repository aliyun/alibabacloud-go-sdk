// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDBResourceGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DeleteDBResourceGroupRequest
	GetDBClusterId() *string
	SetGroupName(v string) *DeleteDBResourceGroupRequest
	GetGroupName() *string
}

type DeleteDBResourceGroupRequest struct {
	// <props="china">The cluster ID of the Enterprise Edition, Basic Edition, or Data Lakehouse Edition.
	//
	// <props="intl">The cluster ID of the Data Lakehouse Edition.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp11q28kvl688****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The name of the resource group.
	//
	// > You can call the [DescribeDBResourceGroup](https://help.aliyun.com/document_detail/612410.html) operation to query the resource group information of a specified cluster, including the resource group name.
	//
	// This parameter is required.
	//
	// example:
	//
	// test_group
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
}

func (s DeleteDBResourceGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDBResourceGroupRequest) GoString() string {
	return s.String()
}

func (s *DeleteDBResourceGroupRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DeleteDBResourceGroupRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *DeleteDBResourceGroupRequest) SetDBClusterId(v string) *DeleteDBResourceGroupRequest {
	s.DBClusterId = &v
	return s
}

func (s *DeleteDBResourceGroupRequest) SetGroupName(v string) *DeleteDBResourceGroupRequest {
	s.GroupName = &v
	return s
}

func (s *DeleteDBResourceGroupRequest) Validate() error {
	return dara.Validate(s)
}
