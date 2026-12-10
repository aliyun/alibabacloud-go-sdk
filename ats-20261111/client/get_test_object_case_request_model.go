// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestObjectCaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCaseId(v int64) *GetTestObjectCaseRequest
	GetCaseId() *int64
	SetCaseVersion(v int64) *GetTestObjectCaseRequest
	GetCaseVersion() *int64
	SetContentDigest(v string) *GetTestObjectCaseRequest
	GetContentDigest() *string
	SetTestObjectRef(v *GetTestObjectCaseRequestTestObjectRef) *GetTestObjectCaseRequest
	GetTestObjectRef() *GetTestObjectCaseRequestTestObjectRef
	SetWorkspaceId(v string) *GetTestObjectCaseRequest
	GetWorkspaceId() *string
}

type GetTestObjectCaseRequest struct {
	// 对象管理用例的数值 ID。
	//
	// This parameter is required.
	CaseId *int64 `json:"CaseId,omitempty" xml:"CaseId,omitempty"`
	// 不可变用例版本号。
	//
	// This parameter is required.
	CaseVersion *int64 `json:"CaseVersion,omitempty" xml:"CaseVersion,omitempty"`
	// 该用例版本的 SHA-256 内容摘要。
	ContentDigest *string `json:"ContentDigest,omitempty" xml:"ContentDigest,omitempty"`
	// ListTestObjects 或 GetTestObject 返回的 current_object 引用。
	//
	// This parameter is required.
	TestObjectRef *GetTestObjectCaseRequestTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetTestObjectCaseRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseRequest) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseRequest) GetCaseId() *int64 {
	return s.CaseId
}

func (s *GetTestObjectCaseRequest) GetCaseVersion() *int64 {
	return s.CaseVersion
}

func (s *GetTestObjectCaseRequest) GetContentDigest() *string {
	return s.ContentDigest
}

func (s *GetTestObjectCaseRequest) GetTestObjectRef() *GetTestObjectCaseRequestTestObjectRef {
	return s.TestObjectRef
}

func (s *GetTestObjectCaseRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTestObjectCaseRequest) SetCaseId(v int64) *GetTestObjectCaseRequest {
	s.CaseId = &v
	return s
}

func (s *GetTestObjectCaseRequest) SetCaseVersion(v int64) *GetTestObjectCaseRequest {
	s.CaseVersion = &v
	return s
}

func (s *GetTestObjectCaseRequest) SetContentDigest(v string) *GetTestObjectCaseRequest {
	s.ContentDigest = &v
	return s
}

func (s *GetTestObjectCaseRequest) SetTestObjectRef(v *GetTestObjectCaseRequestTestObjectRef) *GetTestObjectCaseRequest {
	s.TestObjectRef = v
	return s
}

func (s *GetTestObjectCaseRequest) SetWorkspaceId(v string) *GetTestObjectCaseRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetTestObjectCaseRequest) Validate() error {
	if s.TestObjectRef != nil {
		if err := s.TestObjectRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTestObjectCaseRequestTestObjectRef struct {
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter is required.
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// This parameter is required.
	RefType  *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	Revision *int64  `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s GetTestObjectCaseRequestTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseRequestTestObjectRef) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseRequestTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *GetTestObjectCaseRequestTestObjectRef) GetId() *string {
	return s.Id
}

func (s *GetTestObjectCaseRequestTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetTestObjectCaseRequestTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *GetTestObjectCaseRequestTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *GetTestObjectCaseRequestTestObjectRef) SetDigest(v string) *GetTestObjectCaseRequestTestObjectRef {
	s.Digest = &v
	return s
}

func (s *GetTestObjectCaseRequestTestObjectRef) SetId(v string) *GetTestObjectCaseRequestTestObjectRef {
	s.Id = &v
	return s
}

func (s *GetTestObjectCaseRequestTestObjectRef) SetObjectType(v string) *GetTestObjectCaseRequestTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *GetTestObjectCaseRequestTestObjectRef) SetRefType(v string) *GetTestObjectCaseRequestTestObjectRef {
	s.RefType = &v
	return s
}

func (s *GetTestObjectCaseRequestTestObjectRef) SetRevision(v int64) *GetTestObjectCaseRequestTestObjectRef {
	s.Revision = &v
	return s
}

func (s *GetTestObjectCaseRequestTestObjectRef) Validate() error {
	return dara.Validate(s)
}
