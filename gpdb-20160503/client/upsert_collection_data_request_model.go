// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpsertCollectionDataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCollection(v string) *UpsertCollectionDataRequest
	GetCollection() *string
	SetDBInstanceId(v string) *UpsertCollectionDataRequest
	GetDBInstanceId() *string
	SetNamespace(v string) *UpsertCollectionDataRequest
	GetNamespace() *string
	SetNamespacePassword(v string) *UpsertCollectionDataRequest
	GetNamespacePassword() *string
	SetOwnerId(v int64) *UpsertCollectionDataRequest
	GetOwnerId() *int64
	SetRegionId(v string) *UpsertCollectionDataRequest
	GetRegionId() *string
	SetRows(v []*UpsertCollectionDataRequestRows) *UpsertCollectionDataRequest
	GetRows() []*UpsertCollectionDataRequestRows
	SetWorkspaceId(v string) *UpsertCollectionDataRequest
	GetWorkspaceId() *string
}

type UpsertCollectionDataRequest struct {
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
	Rows []*UpsertCollectionDataRequestRows `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
	// The ID of the workspace that consists of multiple database instances. This parameter and the DBInstanceId parameter cannot be both empty. If both parameters are specified, this parameter takes precedence.
	//
	// example:
	//
	// gp-ws-*****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s UpsertCollectionDataRequest) String() string {
	return dara.Prettify(s)
}

func (s UpsertCollectionDataRequest) GoString() string {
	return s.String()
}

func (s *UpsertCollectionDataRequest) GetCollection() *string {
	return s.Collection
}

func (s *UpsertCollectionDataRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *UpsertCollectionDataRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *UpsertCollectionDataRequest) GetNamespacePassword() *string {
	return s.NamespacePassword
}

func (s *UpsertCollectionDataRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpsertCollectionDataRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpsertCollectionDataRequest) GetRows() []*UpsertCollectionDataRequestRows {
	return s.Rows
}

func (s *UpsertCollectionDataRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpsertCollectionDataRequest) SetCollection(v string) *UpsertCollectionDataRequest {
	s.Collection = &v
	return s
}

func (s *UpsertCollectionDataRequest) SetDBInstanceId(v string) *UpsertCollectionDataRequest {
	s.DBInstanceId = &v
	return s
}

func (s *UpsertCollectionDataRequest) SetNamespace(v string) *UpsertCollectionDataRequest {
	s.Namespace = &v
	return s
}

func (s *UpsertCollectionDataRequest) SetNamespacePassword(v string) *UpsertCollectionDataRequest {
	s.NamespacePassword = &v
	return s
}

func (s *UpsertCollectionDataRequest) SetOwnerId(v int64) *UpsertCollectionDataRequest {
	s.OwnerId = &v
	return s
}

func (s *UpsertCollectionDataRequest) SetRegionId(v string) *UpsertCollectionDataRequest {
	s.RegionId = &v
	return s
}

func (s *UpsertCollectionDataRequest) SetRows(v []*UpsertCollectionDataRequestRows) *UpsertCollectionDataRequest {
	s.Rows = v
	return s
}

func (s *UpsertCollectionDataRequest) SetWorkspaceId(v string) *UpsertCollectionDataRequest {
	s.WorkspaceId = &v
	return s
}

func (s *UpsertCollectionDataRequest) Validate() error {
	if s.Rows != nil {
		for _, item := range s.Rows {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpsertCollectionDataRequestRows struct {
	// The unique ID of the vector data record.
	//
	// > If this parameter is left empty, a unique ID is automatically generated by the database uuidgen function. If this parameter is not empty and conflicts with an existing ID in the database, the value in the database is updated with the data from the API request.
	//
	// example:
	//
	// 854c6949-411c-4b47-aec4-e324735f9574
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The metadata corresponding to the vector data record. The keys must be consistent with the metadata keys defined in the [CreateCollection](https://help.aliyun.com/document_detail/2401497.html) operation.
	//
	// example:
	//
	// {"title":"test title","content":"test content"}
	Metadata map[string]*string `json:"Metadata,omitempty" xml:"Metadata,omitempty"`
	// The list of sparse vector data.
	SparseVector *UpsertCollectionDataRequestRowsSparseVector `json:"SparseVector,omitempty" xml:"SparseVector,omitempty" type:"Struct"`
	// The vector data list. The length must be consistent with the dimensions defined in the [CreateCollection](https://help.aliyun.com/document_detail/2401497.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// [1.0123,-0.1234]
	Vector []*float64 `json:"Vector,omitempty" xml:"Vector,omitempty" type:"Repeated"`
}

func (s UpsertCollectionDataRequestRows) String() string {
	return dara.Prettify(s)
}

func (s UpsertCollectionDataRequestRows) GoString() string {
	return s.String()
}

func (s *UpsertCollectionDataRequestRows) GetId() *string {
	return s.Id
}

func (s *UpsertCollectionDataRequestRows) GetMetadata() map[string]*string {
	return s.Metadata
}

func (s *UpsertCollectionDataRequestRows) GetSparseVector() *UpsertCollectionDataRequestRowsSparseVector {
	return s.SparseVector
}

func (s *UpsertCollectionDataRequestRows) GetVector() []*float64 {
	return s.Vector
}

func (s *UpsertCollectionDataRequestRows) SetId(v string) *UpsertCollectionDataRequestRows {
	s.Id = &v
	return s
}

func (s *UpsertCollectionDataRequestRows) SetMetadata(v map[string]*string) *UpsertCollectionDataRequestRows {
	s.Metadata = v
	return s
}

func (s *UpsertCollectionDataRequestRows) SetSparseVector(v *UpsertCollectionDataRequestRowsSparseVector) *UpsertCollectionDataRequestRows {
	s.SparseVector = v
	return s
}

func (s *UpsertCollectionDataRequestRows) SetVector(v []*float64) *UpsertCollectionDataRequestRows {
	s.Vector = v
	return s
}

func (s *UpsertCollectionDataRequestRows) Validate() error {
	if s.SparseVector != nil {
		if err := s.SparseVector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpsertCollectionDataRequestRowsSparseVector struct {
	// The index array.
	//
	// > The list size cannot exceed 4,000.
	Indices []*int64 `json:"Indices,omitempty" xml:"Indices,omitempty" type:"Repeated"`
	// The sparse vector array.
	Values []*float64 `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s UpsertCollectionDataRequestRowsSparseVector) String() string {
	return dara.Prettify(s)
}

func (s UpsertCollectionDataRequestRowsSparseVector) GoString() string {
	return s.String()
}

func (s *UpsertCollectionDataRequestRowsSparseVector) GetIndices() []*int64 {
	return s.Indices
}

func (s *UpsertCollectionDataRequestRowsSparseVector) GetValues() []*float64 {
	return s.Values
}

func (s *UpsertCollectionDataRequestRowsSparseVector) SetIndices(v []*int64) *UpsertCollectionDataRequestRowsSparseVector {
	s.Indices = v
	return s
}

func (s *UpsertCollectionDataRequestRowsSparseVector) SetValues(v []*float64) *UpsertCollectionDataRequestRowsSparseVector {
	s.Values = v
	return s
}

func (s *UpsertCollectionDataRequestRowsSparseVector) Validate() error {
	return dara.Validate(s)
}
