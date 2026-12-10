// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeatureTestingReferencesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFeatureId(v string) *ListFeatureTestingReferencesShrinkRequest
	GetFeatureId() *string
	SetMaxResults(v int32) *ListFeatureTestingReferencesShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListFeatureTestingReferencesShrinkRequest
	GetNextToken() *string
	SetReferenceType(v string) *ListFeatureTestingReferencesShrinkRequest
	GetReferenceType() *string
	SetTestObjectRefShrink(v string) *ListFeatureTestingReferencesShrinkRequest
	GetTestObjectRefShrink() *string
	SetWorkspaceId(v string) *ListFeatureTestingReferencesShrinkRequest
	GetWorkspaceId() *string
}

type ListFeatureTestingReferencesShrinkRequest struct {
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
	TestObjectRefShrink *string `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListFeatureTestingReferencesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureTestingReferencesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListFeatureTestingReferencesShrinkRequest) GetFeatureId() *string {
	return s.FeatureId
}

func (s *ListFeatureTestingReferencesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFeatureTestingReferencesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFeatureTestingReferencesShrinkRequest) GetReferenceType() *string {
	return s.ReferenceType
}

func (s *ListFeatureTestingReferencesShrinkRequest) GetTestObjectRefShrink() *string {
	return s.TestObjectRefShrink
}

func (s *ListFeatureTestingReferencesShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListFeatureTestingReferencesShrinkRequest) SetFeatureId(v string) *ListFeatureTestingReferencesShrinkRequest {
	s.FeatureId = &v
	return s
}

func (s *ListFeatureTestingReferencesShrinkRequest) SetMaxResults(v int32) *ListFeatureTestingReferencesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListFeatureTestingReferencesShrinkRequest) SetNextToken(v string) *ListFeatureTestingReferencesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListFeatureTestingReferencesShrinkRequest) SetReferenceType(v string) *ListFeatureTestingReferencesShrinkRequest {
	s.ReferenceType = &v
	return s
}

func (s *ListFeatureTestingReferencesShrinkRequest) SetTestObjectRefShrink(v string) *ListFeatureTestingReferencesShrinkRequest {
	s.TestObjectRefShrink = &v
	return s
}

func (s *ListFeatureTestingReferencesShrinkRequest) SetWorkspaceId(v string) *ListFeatureTestingReferencesShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListFeatureTestingReferencesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
