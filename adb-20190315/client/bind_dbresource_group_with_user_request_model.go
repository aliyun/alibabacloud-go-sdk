// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBindDBResourceGroupWithUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *BindDBResourceGroupWithUserRequest
	GetClientToken() *string
	SetDBClusterId(v string) *BindDBResourceGroupWithUserRequest
	GetDBClusterId() *string
	SetGroupName(v string) *BindDBResourceGroupWithUserRequest
	GetGroupName() *string
	SetGroupUser(v string) *BindDBResourceGroupWithUserRequest
	GetGroupUser() *string
	SetOwnerAccount(v string) *BindDBResourceGroupWithUserRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *BindDBResourceGroupWithUserRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *BindDBResourceGroupWithUserRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *BindDBResourceGroupWithUserRequest
	GetResourceOwnerId() *int64
}

type BindDBResourceGroupWithUserRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, and you must ensure that the value is unique among different requests. The token is case-sensitive and can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-t7241****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the Data Warehouse Edition cluster.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the IDs of all Data Warehouse Edition clusters in the target region.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp1ub9grke1****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The name of the resource group.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The database account to be bound. You can bind either a standard database account or a privileged database account.
	//
	// This parameter is required.
	//
	// example:
	//
	// accout
	GroupUser            *string `json:"GroupUser,omitempty" xml:"GroupUser,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s BindDBResourceGroupWithUserRequest) String() string {
	return dara.Prettify(s)
}

func (s BindDBResourceGroupWithUserRequest) GoString() string {
	return s.String()
}

func (s *BindDBResourceGroupWithUserRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *BindDBResourceGroupWithUserRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *BindDBResourceGroupWithUserRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *BindDBResourceGroupWithUserRequest) GetGroupUser() *string {
	return s.GroupUser
}

func (s *BindDBResourceGroupWithUserRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *BindDBResourceGroupWithUserRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *BindDBResourceGroupWithUserRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *BindDBResourceGroupWithUserRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *BindDBResourceGroupWithUserRequest) SetClientToken(v string) *BindDBResourceGroupWithUserRequest {
	s.ClientToken = &v
	return s
}

func (s *BindDBResourceGroupWithUserRequest) SetDBClusterId(v string) *BindDBResourceGroupWithUserRequest {
	s.DBClusterId = &v
	return s
}

func (s *BindDBResourceGroupWithUserRequest) SetGroupName(v string) *BindDBResourceGroupWithUserRequest {
	s.GroupName = &v
	return s
}

func (s *BindDBResourceGroupWithUserRequest) SetGroupUser(v string) *BindDBResourceGroupWithUserRequest {
	s.GroupUser = &v
	return s
}

func (s *BindDBResourceGroupWithUserRequest) SetOwnerAccount(v string) *BindDBResourceGroupWithUserRequest {
	s.OwnerAccount = &v
	return s
}

func (s *BindDBResourceGroupWithUserRequest) SetOwnerId(v int64) *BindDBResourceGroupWithUserRequest {
	s.OwnerId = &v
	return s
}

func (s *BindDBResourceGroupWithUserRequest) SetResourceOwnerAccount(v string) *BindDBResourceGroupWithUserRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *BindDBResourceGroupWithUserRequest) SetResourceOwnerId(v int64) *BindDBResourceGroupWithUserRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *BindDBResourceGroupWithUserRequest) Validate() error {
	return dara.Validate(s)
}
