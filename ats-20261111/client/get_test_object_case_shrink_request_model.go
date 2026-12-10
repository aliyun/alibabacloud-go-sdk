// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestObjectCaseShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCaseId(v int64) *GetTestObjectCaseShrinkRequest
	GetCaseId() *int64
	SetCaseVersion(v int64) *GetTestObjectCaseShrinkRequest
	GetCaseVersion() *int64
	SetContentDigest(v string) *GetTestObjectCaseShrinkRequest
	GetContentDigest() *string
	SetTestObjectRefShrink(v string) *GetTestObjectCaseShrinkRequest
	GetTestObjectRefShrink() *string
	SetWorkspaceId(v string) *GetTestObjectCaseShrinkRequest
	GetWorkspaceId() *string
}

type GetTestObjectCaseShrinkRequest struct {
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
	TestObjectRefShrink *string `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetTestObjectCaseShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseShrinkRequest) GetCaseId() *int64 {
	return s.CaseId
}

func (s *GetTestObjectCaseShrinkRequest) GetCaseVersion() *int64 {
	return s.CaseVersion
}

func (s *GetTestObjectCaseShrinkRequest) GetContentDigest() *string {
	return s.ContentDigest
}

func (s *GetTestObjectCaseShrinkRequest) GetTestObjectRefShrink() *string {
	return s.TestObjectRefShrink
}

func (s *GetTestObjectCaseShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTestObjectCaseShrinkRequest) SetCaseId(v int64) *GetTestObjectCaseShrinkRequest {
	s.CaseId = &v
	return s
}

func (s *GetTestObjectCaseShrinkRequest) SetCaseVersion(v int64) *GetTestObjectCaseShrinkRequest {
	s.CaseVersion = &v
	return s
}

func (s *GetTestObjectCaseShrinkRequest) SetContentDigest(v string) *GetTestObjectCaseShrinkRequest {
	s.ContentDigest = &v
	return s
}

func (s *GetTestObjectCaseShrinkRequest) SetTestObjectRefShrink(v string) *GetTestObjectCaseShrinkRequest {
	s.TestObjectRefShrink = &v
	return s
}

func (s *GetTestObjectCaseShrinkRequest) SetWorkspaceId(v string) *GetTestObjectCaseShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetTestObjectCaseShrinkRequest) Validate() error {
	return dara.Validate(s)
}
