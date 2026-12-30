// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePipelineIncrementallyByAsyncShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContextShrink(v string) *UpdatePipelineIncrementallyByAsyncShrinkRequest
	GetContextShrink() *string
	SetOpTenantId(v int64) *UpdatePipelineIncrementallyByAsyncShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdatePipelineIncrementallyByAsyncShrinkRequest
	GetOpUserId() *string
	SetUpdateCommandShrink(v string) *UpdatePipelineIncrementallyByAsyncShrinkRequest
	GetUpdateCommandShrink() *string
}

type UpdatePipelineIncrementallyByAsyncShrinkRequest struct {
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
	// The ID of the user who performs the operation.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Specifies the existing task and the content to be updated. Provide at least one actual change. Configurations that are not passed retain their original values.
	//
	// This parameter is required.
	UpdateCommandShrink *string `json:"UpdateCommand,omitempty" xml:"UpdateCommand,omitempty"`
}

func (s UpdatePipelineIncrementallyByAsyncShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) GetContextShrink() *string {
	return s.ContextShrink
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) GetUpdateCommandShrink() *string {
	return s.UpdateCommandShrink
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) SetContextShrink(v string) *UpdatePipelineIncrementallyByAsyncShrinkRequest {
	s.ContextShrink = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) SetOpTenantId(v int64) *UpdatePipelineIncrementallyByAsyncShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) SetOpUserId(v string) *UpdatePipelineIncrementallyByAsyncShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) SetUpdateCommandShrink(v string) *UpdatePipelineIncrementallyByAsyncShrinkRequest {
	s.UpdateCommandShrink = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncShrinkRequest) Validate() error {
	return dara.Validate(s)
}
