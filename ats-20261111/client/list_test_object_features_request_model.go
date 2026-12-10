// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectFeaturesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTestObjectFeaturesRequest
	GetMaxResults() *int32
	SetModuleId(v string) *ListTestObjectFeaturesRequest
	GetModuleId() *string
	SetNextToken(v string) *ListTestObjectFeaturesRequest
	GetNextToken() *string
	SetTargetId(v string) *ListTestObjectFeaturesRequest
	GetTargetId() *string
	SetTestObjectRef(v *ListTestObjectFeaturesRequestTestObjectRef) *ListTestObjectFeaturesRequest
	GetTestObjectRef() *ListTestObjectFeaturesRequestTestObjectRef
	SetWorkspaceId(v string) *ListTestObjectFeaturesRequest
	GetWorkspaceId() *string
}

type ListTestObjectFeaturesRequest struct {
	// 本页最多返回的条数，默认 20。
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 功能目录中的模块 UUID。
	ModuleId *string `json:"ModuleId,omitempty" xml:"ModuleId,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// 对象下活动测试目标 UUID。
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
	// ListTestObjects 或 GetTestObject 返回的 current_object 引用。
	//
	// This parameter is required.
	TestObjectRef *ListTestObjectFeaturesRequestTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListTestObjectFeaturesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesRequest) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectFeaturesRequest) GetModuleId() *string {
	return s.ModuleId
}

func (s *ListTestObjectFeaturesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectFeaturesRequest) GetTargetId() *string {
	return s.TargetId
}

func (s *ListTestObjectFeaturesRequest) GetTestObjectRef() *ListTestObjectFeaturesRequestTestObjectRef {
	return s.TestObjectRef
}

func (s *ListTestObjectFeaturesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListTestObjectFeaturesRequest) SetMaxResults(v int32) *ListTestObjectFeaturesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectFeaturesRequest) SetModuleId(v string) *ListTestObjectFeaturesRequest {
	s.ModuleId = &v
	return s
}

func (s *ListTestObjectFeaturesRequest) SetNextToken(v string) *ListTestObjectFeaturesRequest {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectFeaturesRequest) SetTargetId(v string) *ListTestObjectFeaturesRequest {
	s.TargetId = &v
	return s
}

func (s *ListTestObjectFeaturesRequest) SetTestObjectRef(v *ListTestObjectFeaturesRequestTestObjectRef) *ListTestObjectFeaturesRequest {
	s.TestObjectRef = v
	return s
}

func (s *ListTestObjectFeaturesRequest) SetWorkspaceId(v string) *ListTestObjectFeaturesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListTestObjectFeaturesRequest) Validate() error {
	if s.TestObjectRef != nil {
		if err := s.TestObjectRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectFeaturesRequestTestObjectRef struct {
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter is required.
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// This parameter is required.
	RefType  *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	Revision *int64  `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s ListTestObjectFeaturesRequestTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesRequestTestObjectRef) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) GetId() *string {
	return s.Id
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) SetDigest(v string) *ListTestObjectFeaturesRequestTestObjectRef {
	s.Digest = &v
	return s
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) SetId(v string) *ListTestObjectFeaturesRequestTestObjectRef {
	s.Id = &v
	return s
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) SetObjectType(v string) *ListTestObjectFeaturesRequestTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) SetRefType(v string) *ListTestObjectFeaturesRequestTestObjectRef {
	s.RefType = &v
	return s
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) SetRevision(v int64) *ListTestObjectFeaturesRequestTestObjectRef {
	s.Revision = &v
	return s
}

func (s *ListTestObjectFeaturesRequestTestObjectRef) Validate() error {
	return dara.Validate(s)
}
