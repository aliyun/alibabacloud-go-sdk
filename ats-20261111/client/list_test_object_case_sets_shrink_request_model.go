// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectCaseSetsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTestObjectCaseSetsShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTestObjectCaseSetsShrinkRequest
	GetNextToken() *string
	SetTestObjectRefShrink(v string) *ListTestObjectCaseSetsShrinkRequest
	GetTestObjectRefShrink() *string
	SetWorkspaceId(v string) *ListTestObjectCaseSetsShrinkRequest
	GetWorkspaceId() *string
}

type ListTestObjectCaseSetsShrinkRequest struct {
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

func (s ListTestObjectCaseSetsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCaseSetsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListTestObjectCaseSetsShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectCaseSetsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectCaseSetsShrinkRequest) GetTestObjectRefShrink() *string {
	return s.TestObjectRefShrink
}

func (s *ListTestObjectCaseSetsShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListTestObjectCaseSetsShrinkRequest) SetMaxResults(v int32) *ListTestObjectCaseSetsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectCaseSetsShrinkRequest) SetNextToken(v string) *ListTestObjectCaseSetsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectCaseSetsShrinkRequest) SetTestObjectRefShrink(v string) *ListTestObjectCaseSetsShrinkRequest {
	s.TestObjectRefShrink = &v
	return s
}

func (s *ListTestObjectCaseSetsShrinkRequest) SetWorkspaceId(v string) *ListTestObjectCaseSetsShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListTestObjectCaseSetsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
