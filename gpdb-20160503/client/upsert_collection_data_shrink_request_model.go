// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpsertCollectionDataShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCollection(v string) *UpsertCollectionDataShrinkRequest
	GetCollection() *string
	SetDBInstanceId(v string) *UpsertCollectionDataShrinkRequest
	GetDBInstanceId() *string
	SetNamespace(v string) *UpsertCollectionDataShrinkRequest
	GetNamespace() *string
	SetNamespacePassword(v string) *UpsertCollectionDataShrinkRequest
	GetNamespacePassword() *string
	SetOwnerId(v int64) *UpsertCollectionDataShrinkRequest
	GetOwnerId() *int64
	SetRegionId(v string) *UpsertCollectionDataShrinkRequest
	GetRegionId() *string
	SetRowsShrink(v string) *UpsertCollectionDataShrinkRequest
	GetRowsShrink() *string
	SetWorkspaceId(v string) *UpsertCollectionDataShrinkRequest
	GetWorkspaceId() *string
}

type UpsertCollectionDataShrinkRequest struct {
	// The collection name.
	//
	// > You can create a collection by calling [CreateCollection](https://help.aliyun.com/document_detail/2401497.html) and view the list of collections by calling [ListCollections](https://help.aliyun.com/document_detail/2401503.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// document
	Collection *string `json:"Collection,omitempty" xml:"Collection,omitempty"`
	// The instance ID.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to query the details of all AnalyticDB for PostgreSQL instances in a specified region, including the instance IDs.
	//
	// example:
	//
	// gp-bp152460513z****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The namespace used for tenant isolation. Default value: public.
	//
	// > You can create a namespace by calling [CreateNamespace](https://help.aliyun.com/document_detail/2401495.html) and view the list of namespaces by calling [ListNamespaces](https://help.aliyun.com/document_detail/2401502.html).
	//
	// example:
	//
	// mynamespace
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The password for the namespace.
	//
	// This parameter is required.
	//
	// example:
	//
	// testpassword
	NamespacePassword *string `json:"NamespacePassword,omitempty" xml:"NamespacePassword,omitempty"`
	OwnerId           *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of vector data.
	RowsShrink *string `json:"Rows,omitempty" xml:"Rows,omitempty"`
	// The ID of the workspace that consists of multiple database instances. This parameter and the DBInstanceId parameter cannot be both empty. If both parameters are specified, this parameter takes precedence.
	//
	// example:
	//
	// gp-ws-*****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s UpsertCollectionDataShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpsertCollectionDataShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpsertCollectionDataShrinkRequest) GetCollection() *string {
	return s.Collection
}

func (s *UpsertCollectionDataShrinkRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *UpsertCollectionDataShrinkRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *UpsertCollectionDataShrinkRequest) GetNamespacePassword() *string {
	return s.NamespacePassword
}

func (s *UpsertCollectionDataShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpsertCollectionDataShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpsertCollectionDataShrinkRequest) GetRowsShrink() *string {
	return s.RowsShrink
}

func (s *UpsertCollectionDataShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpsertCollectionDataShrinkRequest) SetCollection(v string) *UpsertCollectionDataShrinkRequest {
	s.Collection = &v
	return s
}

func (s *UpsertCollectionDataShrinkRequest) SetDBInstanceId(v string) *UpsertCollectionDataShrinkRequest {
	s.DBInstanceId = &v
	return s
}

func (s *UpsertCollectionDataShrinkRequest) SetNamespace(v string) *UpsertCollectionDataShrinkRequest {
	s.Namespace = &v
	return s
}

func (s *UpsertCollectionDataShrinkRequest) SetNamespacePassword(v string) *UpsertCollectionDataShrinkRequest {
	s.NamespacePassword = &v
	return s
}

func (s *UpsertCollectionDataShrinkRequest) SetOwnerId(v int64) *UpsertCollectionDataShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *UpsertCollectionDataShrinkRequest) SetRegionId(v string) *UpsertCollectionDataShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *UpsertCollectionDataShrinkRequest) SetRowsShrink(v string) *UpsertCollectionDataShrinkRequest {
	s.RowsShrink = &v
	return s
}

func (s *UpsertCollectionDataShrinkRequest) SetWorkspaceId(v string) *UpsertCollectionDataShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *UpsertCollectionDataShrinkRequest) Validate() error {
	return dara.Validate(s)
}
