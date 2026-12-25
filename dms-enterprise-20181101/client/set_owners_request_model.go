// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetOwnersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOwnerIds(v string) *SetOwnersRequest
	GetOwnerIds() *string
	SetOwnerType(v string) *SetOwnersRequest
	GetOwnerType() *string
	SetResourceId(v string) *SetOwnersRequest
	GetResourceId() *string
	SetTid(v int64) *SetOwnersRequest
	GetTid() *int64
}

type SetOwnersRequest struct {
	// The user IDs of the owners. Separate multiple user IDs with commas (,). You can call the [GetUser](https://help.aliyun.com/document_detail/147098.html) or [ListUsers](https://help.aliyun.com/document_detail/141938.html) operation to obtain the value of UserId.
	//
	// > The parameter name for the user ID is UserId.
	//
	// This parameter is required.
	//
	// example:
	//
	// 51****
	OwnerIds *string `json:"OwnerIds,omitempty" xml:"OwnerIds,omitempty"`
	// The owner type. Valid values:
	//
	// - INSTANCE: the owner of an instance.
	//
	// - DATABASE: the owner of a physical database.
	//
	// - LOGIC_DATABASE: the owner of a logical database.
	//
	// - TABLE: the owner of a physical table.
	//
	// - LOGIC_TABLE: the owner of a logical table.
	//
	// This parameter is required.
	//
	// example:
	//
	// INSTANCE
	OwnerType *string `json:"OwnerType,omitempty" xml:"OwnerType,omitempty"`
	// The resource ID. The resource ID varies based on the owner type. The mappings between owner types and resource IDs are as follows:
	//
	// - INSTANCE: the InstanceId of the instance. You can call the [ListInstances](https://help.aliyun.com/document_detail/141936.html) operation to obtain the value of this parameter.
	//
	// - DATABASE: the DatabaseId of the physical database. You can call the [ListDatabases](https://help.aliyun.com/document_detail/141873.html) operation to obtain the value of this parameter.
	//
	// - LOGIC_DATABASE: the DatabaseId of the logical database. You can call the [ListLogicDatabases](https://help.aliyun.com/document_detail/141874.html) operation to obtain the value of this parameter.
	//
	// - TABLE: the TableId of the physical table. You can call the [ListTables](https://help.aliyun.com/document_detail/141878.html) operation to obtain the value of this parameter.
	//
	// - LOGIC_TABLE: the TableId of the logical table. You can call the [ListLogicTables](https://help.aliyun.com/document_detail/141875.html) operation to obtain the value of this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 174****
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The tenant ID.
	//
	// > Move the pointer over the profile picture in the upper-right corner of the page to view the tenant ID. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s SetOwnersRequest) String() string {
	return dara.Prettify(s)
}

func (s SetOwnersRequest) GoString() string {
	return s.String()
}

func (s *SetOwnersRequest) GetOwnerIds() *string {
	return s.OwnerIds
}

func (s *SetOwnersRequest) GetOwnerType() *string {
	return s.OwnerType
}

func (s *SetOwnersRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *SetOwnersRequest) GetTid() *int64 {
	return s.Tid
}

func (s *SetOwnersRequest) SetOwnerIds(v string) *SetOwnersRequest {
	s.OwnerIds = &v
	return s
}

func (s *SetOwnersRequest) SetOwnerType(v string) *SetOwnersRequest {
	s.OwnerType = &v
	return s
}

func (s *SetOwnersRequest) SetResourceId(v string) *SetOwnersRequest {
	s.ResourceId = &v
	return s
}

func (s *SetOwnersRequest) SetTid(v int64) *SetOwnersRequest {
	s.Tid = &v
	return s
}

func (s *SetOwnersRequest) Validate() error {
	return dara.Validate(s)
}
