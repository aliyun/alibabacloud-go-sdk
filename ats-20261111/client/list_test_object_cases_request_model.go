// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectCasesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCaseSetId(v int64) *ListTestObjectCasesRequest
	GetCaseSetId() *int64
	SetMaxResults(v int32) *ListTestObjectCasesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTestObjectCasesRequest
	GetNextToken() *string
	SetTestObjectRef(v *ListTestObjectCasesRequestTestObjectRef) *ListTestObjectCasesRequest
	GetTestObjectRef() *ListTestObjectCasesRequestTestObjectRef
	SetWorkspaceId(v string) *ListTestObjectCasesRequest
	GetWorkspaceId() *string
}

type ListTestObjectCasesRequest struct {
	// 对象管理用例集的数值 ID。
	CaseSetId *int64 `json:"CaseSetId,omitempty" xml:"CaseSetId,omitempty"`
	// 本页最多返回的条数，默认 20。
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// ListTestObjects 或 GetTestObject 返回的 current_object 引用。
	//
	// This parameter is required.
	TestObjectRef *ListTestObjectCasesRequestTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListTestObjectCasesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCasesRequest) GoString() string {
	return s.String()
}

func (s *ListTestObjectCasesRequest) GetCaseSetId() *int64 {
	return s.CaseSetId
}

func (s *ListTestObjectCasesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectCasesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectCasesRequest) GetTestObjectRef() *ListTestObjectCasesRequestTestObjectRef {
	return s.TestObjectRef
}

func (s *ListTestObjectCasesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListTestObjectCasesRequest) SetCaseSetId(v int64) *ListTestObjectCasesRequest {
	s.CaseSetId = &v
	return s
}

func (s *ListTestObjectCasesRequest) SetMaxResults(v int32) *ListTestObjectCasesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectCasesRequest) SetNextToken(v string) *ListTestObjectCasesRequest {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectCasesRequest) SetTestObjectRef(v *ListTestObjectCasesRequestTestObjectRef) *ListTestObjectCasesRequest {
	s.TestObjectRef = v
	return s
}

func (s *ListTestObjectCasesRequest) SetWorkspaceId(v string) *ListTestObjectCasesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListTestObjectCasesRequest) Validate() error {
	if s.TestObjectRef != nil {
		if err := s.TestObjectRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectCasesRequestTestObjectRef struct {
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter is required.
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// This parameter is required.
	RefType  *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	Revision *int64  `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s ListTestObjectCasesRequestTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCasesRequestTestObjectRef) GoString() string {
	return s.String()
}

func (s *ListTestObjectCasesRequestTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *ListTestObjectCasesRequestTestObjectRef) GetId() *string {
	return s.Id
}

func (s *ListTestObjectCasesRequestTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListTestObjectCasesRequestTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *ListTestObjectCasesRequestTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *ListTestObjectCasesRequestTestObjectRef) SetDigest(v string) *ListTestObjectCasesRequestTestObjectRef {
	s.Digest = &v
	return s
}

func (s *ListTestObjectCasesRequestTestObjectRef) SetId(v string) *ListTestObjectCasesRequestTestObjectRef {
	s.Id = &v
	return s
}

func (s *ListTestObjectCasesRequestTestObjectRef) SetObjectType(v string) *ListTestObjectCasesRequestTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *ListTestObjectCasesRequestTestObjectRef) SetRefType(v string) *ListTestObjectCasesRequestTestObjectRef {
	s.RefType = &v
	return s
}

func (s *ListTestObjectCasesRequestTestObjectRef) SetRevision(v int64) *ListTestObjectCasesRequestTestObjectRef {
	s.Revision = &v
	return s
}

func (s *ListTestObjectCasesRequestTestObjectRef) Validate() error {
	return dara.Validate(s)
}
