// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iComparePipelineVersionsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCompareCommandShrink(v string) *ComparePipelineVersionsShrinkRequest
	GetCompareCommandShrink() *string
	SetContextShrink(v string) *ComparePipelineVersionsShrinkRequest
	GetContextShrink() *string
	SetOpTenantId(v int64) *ComparePipelineVersionsShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ComparePipelineVersionsShrinkRequest
	GetOpUserId() *string
}

type ComparePipelineVersionsShrinkRequest struct {
	// Specifies the pipeline and version numbers to be compared. If only PipelineId is provided, the current draft and the online version are compared.
	//
	// This parameter is required.
	CompareCommandShrink *string `json:"CompareCommand,omitempty" xml:"CompareCommand,omitempty"`
	// The request context information.
	//
	// This parameter is required.
	ContextShrink *string `json:"Context,omitempty" xml:"Context,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
}

func (s ComparePipelineVersionsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsShrinkRequest) GetCompareCommandShrink() *string {
	return s.CompareCommandShrink
}

func (s *ComparePipelineVersionsShrinkRequest) GetContextShrink() *string {
	return s.ContextShrink
}

func (s *ComparePipelineVersionsShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ComparePipelineVersionsShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ComparePipelineVersionsShrinkRequest) SetCompareCommandShrink(v string) *ComparePipelineVersionsShrinkRequest {
	s.CompareCommandShrink = &v
	return s
}

func (s *ComparePipelineVersionsShrinkRequest) SetContextShrink(v string) *ComparePipelineVersionsShrinkRequest {
	s.ContextShrink = &v
	return s
}

func (s *ComparePipelineVersionsShrinkRequest) SetOpTenantId(v int64) *ComparePipelineVersionsShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ComparePipelineVersionsShrinkRequest) SetOpUserId(v string) *ComparePipelineVersionsShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ComparePipelineVersionsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
