// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectFeaturesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTestObjectFeaturesShrinkRequest
	GetMaxResults() *int32
	SetModuleId(v string) *ListTestObjectFeaturesShrinkRequest
	GetModuleId() *string
	SetNextToken(v string) *ListTestObjectFeaturesShrinkRequest
	GetNextToken() *string
	SetTargetId(v string) *ListTestObjectFeaturesShrinkRequest
	GetTargetId() *string
	SetTestObjectRefShrink(v string) *ListTestObjectFeaturesShrinkRequest
	GetTestObjectRefShrink() *string
	SetWorkspaceId(v string) *ListTestObjectFeaturesShrinkRequest
	GetWorkspaceId() *string
}

type ListTestObjectFeaturesShrinkRequest struct {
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
	TestObjectRefShrink *string `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListTestObjectFeaturesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectFeaturesShrinkRequest) GetModuleId() *string {
	return s.ModuleId
}

func (s *ListTestObjectFeaturesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectFeaturesShrinkRequest) GetTargetId() *string {
	return s.TargetId
}

func (s *ListTestObjectFeaturesShrinkRequest) GetTestObjectRefShrink() *string {
	return s.TestObjectRefShrink
}

func (s *ListTestObjectFeaturesShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListTestObjectFeaturesShrinkRequest) SetMaxResults(v int32) *ListTestObjectFeaturesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectFeaturesShrinkRequest) SetModuleId(v string) *ListTestObjectFeaturesShrinkRequest {
	s.ModuleId = &v
	return s
}

func (s *ListTestObjectFeaturesShrinkRequest) SetNextToken(v string) *ListTestObjectFeaturesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectFeaturesShrinkRequest) SetTargetId(v string) *ListTestObjectFeaturesShrinkRequest {
	s.TargetId = &v
	return s
}

func (s *ListTestObjectFeaturesShrinkRequest) SetTestObjectRefShrink(v string) *ListTestObjectFeaturesShrinkRequest {
	s.TestObjectRefShrink = &v
	return s
}

func (s *ListTestObjectFeaturesShrinkRequest) SetWorkspaceId(v string) *ListTestObjectFeaturesShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListTestObjectFeaturesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
