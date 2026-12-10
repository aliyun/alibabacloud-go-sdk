// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeatureDesignCasesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFeatureId(v string) *ListFeatureDesignCasesShrinkRequest
	GetFeatureId() *string
	SetMaxResults(v int32) *ListFeatureDesignCasesShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListFeatureDesignCasesShrinkRequest
	GetNextToken() *string
	SetTestObjectRefShrink(v string) *ListFeatureDesignCasesShrinkRequest
	GetTestObjectRefShrink() *string
	SetWorkspaceId(v string) *ListFeatureDesignCasesShrinkRequest
	GetWorkspaceId() *string
}

type ListFeatureDesignCasesShrinkRequest struct {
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
	TestObjectRefShrink *string `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListFeatureDesignCasesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureDesignCasesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListFeatureDesignCasesShrinkRequest) GetFeatureId() *string {
	return s.FeatureId
}

func (s *ListFeatureDesignCasesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFeatureDesignCasesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFeatureDesignCasesShrinkRequest) GetTestObjectRefShrink() *string {
	return s.TestObjectRefShrink
}

func (s *ListFeatureDesignCasesShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListFeatureDesignCasesShrinkRequest) SetFeatureId(v string) *ListFeatureDesignCasesShrinkRequest {
	s.FeatureId = &v
	return s
}

func (s *ListFeatureDesignCasesShrinkRequest) SetMaxResults(v int32) *ListFeatureDesignCasesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListFeatureDesignCasesShrinkRequest) SetNextToken(v string) *ListFeatureDesignCasesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListFeatureDesignCasesShrinkRequest) SetTestObjectRefShrink(v string) *ListFeatureDesignCasesShrinkRequest {
	s.TestObjectRefShrink = &v
	return s
}

func (s *ListFeatureDesignCasesShrinkRequest) SetWorkspaceId(v string) *ListFeatureDesignCasesShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListFeatureDesignCasesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
