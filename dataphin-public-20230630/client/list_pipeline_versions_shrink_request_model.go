// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineVersionsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContextShrink(v string) *ListPipelineVersionsShrinkRequest
	GetContextShrink() *string
	SetOpTenantId(v int64) *ListPipelineVersionsShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListPipelineVersionsShrinkRequest
	GetOpUserId() *string
	SetQueryIdShrink(v string) *ListPipelineVersionsShrinkRequest
	GetQueryIdShrink() *string
}

type ListPipelineVersionsShrinkRequest struct {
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
	// The ID of the operating user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The task identifier used to query submit records. You must specify one and only one of PipelineId, FileId, or NodeId.
	//
	// This parameter is required.
	QueryIdShrink *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
}

func (s ListPipelineVersionsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineVersionsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListPipelineVersionsShrinkRequest) GetContextShrink() *string {
	return s.ContextShrink
}

func (s *ListPipelineVersionsShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListPipelineVersionsShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListPipelineVersionsShrinkRequest) GetQueryIdShrink() *string {
	return s.QueryIdShrink
}

func (s *ListPipelineVersionsShrinkRequest) SetContextShrink(v string) *ListPipelineVersionsShrinkRequest {
	s.ContextShrink = &v
	return s
}

func (s *ListPipelineVersionsShrinkRequest) SetOpTenantId(v int64) *ListPipelineVersionsShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListPipelineVersionsShrinkRequest) SetOpUserId(v string) *ListPipelineVersionsShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ListPipelineVersionsShrinkRequest) SetQueryIdShrink(v string) *ListPipelineVersionsShrinkRequest {
	s.QueryIdShrink = &v
	return s
}

func (s *ListPipelineVersionsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
