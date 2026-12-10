// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectCaseSetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTestObjectCaseSetsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTestObjectCaseSetsRequest
	GetNextToken() *string
	SetTestObjectRef(v *ListTestObjectCaseSetsRequestTestObjectRef) *ListTestObjectCaseSetsRequest
	GetTestObjectRef() *ListTestObjectCaseSetsRequestTestObjectRef
	SetWorkspaceId(v string) *ListTestObjectCaseSetsRequest
	GetWorkspaceId() *string
}

type ListTestObjectCaseSetsRequest struct {
	// 本页最多返回的条数，默认 20。
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// ListTestObjects 或 GetTestObject 返回的 current_object 引用。
	//
	// This parameter is required.
	TestObjectRef *ListTestObjectCaseSetsRequestTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListTestObjectCaseSetsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCaseSetsRequest) GoString() string {
	return s.String()
}

func (s *ListTestObjectCaseSetsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectCaseSetsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectCaseSetsRequest) GetTestObjectRef() *ListTestObjectCaseSetsRequestTestObjectRef {
	return s.TestObjectRef
}

func (s *ListTestObjectCaseSetsRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListTestObjectCaseSetsRequest) SetMaxResults(v int32) *ListTestObjectCaseSetsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectCaseSetsRequest) SetNextToken(v string) *ListTestObjectCaseSetsRequest {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectCaseSetsRequest) SetTestObjectRef(v *ListTestObjectCaseSetsRequestTestObjectRef) *ListTestObjectCaseSetsRequest {
	s.TestObjectRef = v
	return s
}

func (s *ListTestObjectCaseSetsRequest) SetWorkspaceId(v string) *ListTestObjectCaseSetsRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListTestObjectCaseSetsRequest) Validate() error {
	if s.TestObjectRef != nil {
		if err := s.TestObjectRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectCaseSetsRequestTestObjectRef struct {
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter is required.
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// This parameter is required.
	RefType  *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	Revision *int64  `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s ListTestObjectCaseSetsRequestTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCaseSetsRequestTestObjectRef) GoString() string {
	return s.String()
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) GetId() *string {
	return s.Id
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) SetDigest(v string) *ListTestObjectCaseSetsRequestTestObjectRef {
	s.Digest = &v
	return s
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) SetId(v string) *ListTestObjectCaseSetsRequestTestObjectRef {
	s.Id = &v
	return s
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) SetObjectType(v string) *ListTestObjectCaseSetsRequestTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) SetRefType(v string) *ListTestObjectCaseSetsRequestTestObjectRef {
	s.RefType = &v
	return s
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) SetRevision(v int64) *ListTestObjectCaseSetsRequestTestObjectRef {
	s.Revision = &v
	return s
}

func (s *ListTestObjectCaseSetsRequestTestObjectRef) Validate() error {
	return dara.Validate(s)
}
