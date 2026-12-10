// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectCasesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCaseSetId(v int64) *ListTestObjectCasesShrinkRequest
	GetCaseSetId() *int64
	SetMaxResults(v int32) *ListTestObjectCasesShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTestObjectCasesShrinkRequest
	GetNextToken() *string
	SetTestObjectRefShrink(v string) *ListTestObjectCasesShrinkRequest
	GetTestObjectRefShrink() *string
	SetWorkspaceId(v string) *ListTestObjectCasesShrinkRequest
	GetWorkspaceId() *string
}

type ListTestObjectCasesShrinkRequest struct {
	// 对象管理用例集的数值 ID。
	CaseSetId *int64 `json:"CaseSetId,omitempty" xml:"CaseSetId,omitempty"`
	// 本页最多返回的条数，默认 20。
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// ListTestObjects 或 GetTestObject 返回的 current_object 引用。
	//
	// This parameter is required.
	TestObjectRefShrink *string `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListTestObjectCasesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCasesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListTestObjectCasesShrinkRequest) GetCaseSetId() *int64 {
	return s.CaseSetId
}

func (s *ListTestObjectCasesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectCasesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectCasesShrinkRequest) GetTestObjectRefShrink() *string {
	return s.TestObjectRefShrink
}

func (s *ListTestObjectCasesShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListTestObjectCasesShrinkRequest) SetCaseSetId(v int64) *ListTestObjectCasesShrinkRequest {
	s.CaseSetId = &v
	return s
}

func (s *ListTestObjectCasesShrinkRequest) SetMaxResults(v int32) *ListTestObjectCasesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectCasesShrinkRequest) SetNextToken(v string) *ListTestObjectCasesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectCasesShrinkRequest) SetTestObjectRefShrink(v string) *ListTestObjectCasesShrinkRequest {
	s.TestObjectRefShrink = &v
	return s
}

func (s *ListTestObjectCasesShrinkRequest) SetWorkspaceId(v string) *ListTestObjectCasesShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListTestObjectCasesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
