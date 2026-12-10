// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeatureTestingReferencesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFeatureId(v string) *ListFeatureTestingReferencesRequest
	GetFeatureId() *string
	SetMaxResults(v int32) *ListFeatureTestingReferencesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListFeatureTestingReferencesRequest
	GetNextToken() *string
	SetReferenceType(v string) *ListFeatureTestingReferencesRequest
	GetReferenceType() *string
	SetTestObjectRef(v *ListFeatureTestingReferencesRequestTestObjectRef) *ListFeatureTestingReferencesRequest
	GetTestObjectRef() *ListFeatureTestingReferencesRequestTestObjectRef
	SetWorkspaceId(v string) *ListFeatureTestingReferencesRequest
	GetWorkspaceId() *string
}

type ListFeatureTestingReferencesRequest struct {
	// 功能目录中的真实功能 UUID。
	//
	// This parameter is required.
	FeatureId *string `json:"FeatureId,omitempty" xml:"FeatureId,omitempty"`
	// 本页最多返回的条数，默认 20。
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// task_scope 读取已确认任务，execution 读取已持久化执行范围中的引用。
	//
	// This parameter is required.
	ReferenceType *string `json:"ReferenceType,omitempty" xml:"ReferenceType,omitempty"`
	// ListTestObjects 或 GetTestObject 返回的 current_object 引用。
	//
	// This parameter is required.
	TestObjectRef *ListFeatureTestingReferencesRequestTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListFeatureTestingReferencesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureTestingReferencesRequest) GoString() string {
	return s.String()
}

func (s *ListFeatureTestingReferencesRequest) GetFeatureId() *string {
	return s.FeatureId
}

func (s *ListFeatureTestingReferencesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFeatureTestingReferencesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFeatureTestingReferencesRequest) GetReferenceType() *string {
	return s.ReferenceType
}

func (s *ListFeatureTestingReferencesRequest) GetTestObjectRef() *ListFeatureTestingReferencesRequestTestObjectRef {
	return s.TestObjectRef
}

func (s *ListFeatureTestingReferencesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListFeatureTestingReferencesRequest) SetFeatureId(v string) *ListFeatureTestingReferencesRequest {
	s.FeatureId = &v
	return s
}

func (s *ListFeatureTestingReferencesRequest) SetMaxResults(v int32) *ListFeatureTestingReferencesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListFeatureTestingReferencesRequest) SetNextToken(v string) *ListFeatureTestingReferencesRequest {
	s.NextToken = &v
	return s
}

func (s *ListFeatureTestingReferencesRequest) SetReferenceType(v string) *ListFeatureTestingReferencesRequest {
	s.ReferenceType = &v
	return s
}

func (s *ListFeatureTestingReferencesRequest) SetTestObjectRef(v *ListFeatureTestingReferencesRequestTestObjectRef) *ListFeatureTestingReferencesRequest {
	s.TestObjectRef = v
	return s
}

func (s *ListFeatureTestingReferencesRequest) SetWorkspaceId(v string) *ListFeatureTestingReferencesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListFeatureTestingReferencesRequest) Validate() error {
	if s.TestObjectRef != nil {
		if err := s.TestObjectRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFeatureTestingReferencesRequestTestObjectRef struct {
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter is required.
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// This parameter is required.
	RefType  *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	Revision *int64  `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s ListFeatureTestingReferencesRequestTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureTestingReferencesRequestTestObjectRef) GoString() string {
	return s.String()
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) GetId() *string {
	return s.Id
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) SetDigest(v string) *ListFeatureTestingReferencesRequestTestObjectRef {
	s.Digest = &v
	return s
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) SetId(v string) *ListFeatureTestingReferencesRequestTestObjectRef {
	s.Id = &v
	return s
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) SetObjectType(v string) *ListFeatureTestingReferencesRequestTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) SetRefType(v string) *ListFeatureTestingReferencesRequestTestObjectRef {
	s.RefType = &v
	return s
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) SetRevision(v int64) *ListFeatureTestingReferencesRequestTestObjectRef {
	s.Revision = &v
	return s
}

func (s *ListFeatureTestingReferencesRequestTestObjectRef) Validate() error {
	return dara.Validate(s)
}
