// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestObjectShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncludeOverviewMetrics(v bool) *GetTestObjectShrinkRequest
	GetIncludeOverviewMetrics() *bool
	SetTestObjectRefShrink(v string) *GetTestObjectShrinkRequest
	GetTestObjectRefShrink() *string
	SetWorkspaceId(v string) *GetTestObjectShrinkRequest
	GetWorkspaceId() *string
}

type GetTestObjectShrinkRequest struct {
	// 请求 current_object 所选目标类型的功能覆盖与最近可见终态测试摘要。
	//
	// example:
	//
	// true
	IncludeOverviewMetrics *bool `json:"IncludeOverviewMetrics,omitempty" xml:"IncludeOverviewMetrics,omitempty"`
	// 测试对象引用。可从 ListTestObjects 获取。查询当前对象时使用类型和 ID，引用智能体快照时同时提供版本和摘要。
	//
	// This parameter is required.
	TestObjectRefShrink *string `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetTestObjectShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetTestObjectShrinkRequest) GetIncludeOverviewMetrics() *bool {
	return s.IncludeOverviewMetrics
}

func (s *GetTestObjectShrinkRequest) GetTestObjectRefShrink() *string {
	return s.TestObjectRefShrink
}

func (s *GetTestObjectShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTestObjectShrinkRequest) SetIncludeOverviewMetrics(v bool) *GetTestObjectShrinkRequest {
	s.IncludeOverviewMetrics = &v
	return s
}

func (s *GetTestObjectShrinkRequest) SetTestObjectRefShrink(v string) *GetTestObjectShrinkRequest {
	s.TestObjectRefShrink = &v
	return s
}

func (s *GetTestObjectShrinkRequest) SetWorkspaceId(v string) *GetTestObjectShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetTestObjectShrinkRequest) Validate() error {
	return dara.Validate(s)
}
