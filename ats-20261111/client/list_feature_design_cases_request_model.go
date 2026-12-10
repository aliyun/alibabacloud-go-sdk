// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeatureDesignCasesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFeatureId(v string) *ListFeatureDesignCasesRequest
	GetFeatureId() *string
	SetMaxResults(v int32) *ListFeatureDesignCasesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListFeatureDesignCasesRequest
	GetNextToken() *string
	SetTestObjectRef(v *ListFeatureDesignCasesRequestTestObjectRef) *ListFeatureDesignCasesRequest
	GetTestObjectRef() *ListFeatureDesignCasesRequestTestObjectRef
	SetWorkspaceId(v string) *ListFeatureDesignCasesRequest
	GetWorkspaceId() *string
}

type ListFeatureDesignCasesRequest struct {
	// 功能目录中的真实功能 UUID。
	//
	// This parameter is required.
	FeatureId *string `json:"FeatureId,omitempty" xml:"FeatureId,omitempty"`
	// 本页最多返回的条数，默认 20。
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// ListTestObjects 或 GetTestObject 返回的 current_object 引用。
	//
	// This parameter is required.
	TestObjectRef *ListFeatureDesignCasesRequestTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListFeatureDesignCasesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureDesignCasesRequest) GoString() string {
	return s.String()
}

func (s *ListFeatureDesignCasesRequest) GetFeatureId() *string {
	return s.FeatureId
}

func (s *ListFeatureDesignCasesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFeatureDesignCasesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFeatureDesignCasesRequest) GetTestObjectRef() *ListFeatureDesignCasesRequestTestObjectRef {
	return s.TestObjectRef
}

func (s *ListFeatureDesignCasesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListFeatureDesignCasesRequest) SetFeatureId(v string) *ListFeatureDesignCasesRequest {
	s.FeatureId = &v
	return s
}

func (s *ListFeatureDesignCasesRequest) SetMaxResults(v int32) *ListFeatureDesignCasesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListFeatureDesignCasesRequest) SetNextToken(v string) *ListFeatureDesignCasesRequest {
	s.NextToken = &v
	return s
}

func (s *ListFeatureDesignCasesRequest) SetTestObjectRef(v *ListFeatureDesignCasesRequestTestObjectRef) *ListFeatureDesignCasesRequest {
	s.TestObjectRef = v
	return s
}

func (s *ListFeatureDesignCasesRequest) SetWorkspaceId(v string) *ListFeatureDesignCasesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListFeatureDesignCasesRequest) Validate() error {
	if s.TestObjectRef != nil {
		if err := s.TestObjectRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFeatureDesignCasesRequestTestObjectRef struct {
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter is required.
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// This parameter is required.
	RefType  *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	Revision *int64  `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s ListFeatureDesignCasesRequestTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureDesignCasesRequestTestObjectRef) GoString() string {
	return s.String()
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) GetId() *string {
	return s.Id
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) SetDigest(v string) *ListFeatureDesignCasesRequestTestObjectRef {
	s.Digest = &v
	return s
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) SetId(v string) *ListFeatureDesignCasesRequestTestObjectRef {
	s.Id = &v
	return s
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) SetObjectType(v string) *ListFeatureDesignCasesRequestTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) SetRefType(v string) *ListFeatureDesignCasesRequestTestObjectRef {
	s.RefType = &v
	return s
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) SetRevision(v int64) *ListFeatureDesignCasesRequestTestObjectRef {
	s.Revision = &v
	return s
}

func (s *ListFeatureDesignCasesRequestTestObjectRef) Validate() error {
	return dara.Validate(s)
}
