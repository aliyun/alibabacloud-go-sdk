// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePipelineIncrementallyShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContextShrink(v string) *UpdatePipelineIncrementallyShrinkRequest
	GetContextShrink() *string
	SetOpTenantId(v int64) *UpdatePipelineIncrementallyShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdatePipelineIncrementallyShrinkRequest
	GetOpUserId() *string
	SetUpdateCommandShrink(v string) *UpdatePipelineIncrementallyShrinkRequest
	GetUpdateCommandShrink() *string
}

type UpdatePipelineIncrementallyShrinkRequest struct {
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

func (s UpdatePipelineIncrementallyShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyShrinkRequest) GetContextShrink() *string {
	return s.ContextShrink
}

func (s *UpdatePipelineIncrementallyShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdatePipelineIncrementallyShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdatePipelineIncrementallyShrinkRequest) GetUpdateCommandShrink() *string {
	return s.UpdateCommandShrink
}

func (s *UpdatePipelineIncrementallyShrinkRequest) SetContextShrink(v string) *UpdatePipelineIncrementallyShrinkRequest {
	s.ContextShrink = &v
	return s
}

func (s *UpdatePipelineIncrementallyShrinkRequest) SetOpTenantId(v int64) *UpdatePipelineIncrementallyShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdatePipelineIncrementallyShrinkRequest) SetOpUserId(v string) *UpdatePipelineIncrementallyShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdatePipelineIncrementallyShrinkRequest) SetUpdateCommandShrink(v string) *UpdatePipelineIncrementallyShrinkRequest {
	s.UpdateCommandShrink = &v
	return s
}

func (s *UpdatePipelineIncrementallyShrinkRequest) Validate() error {
	return dara.Validate(s)
}
