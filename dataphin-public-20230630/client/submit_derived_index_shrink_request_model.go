// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitDerivedIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *SubmitDerivedIndexShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *SubmitDerivedIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SubmitDerivedIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *SubmitDerivedIndexShrinkRequest
	GetProjectId() *int64
}

type SubmitDerivedIndexShrinkRequest struct {
	// The request command.
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operating user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. All derived metrics must belong to this project. Basic mode operates on the production environment, and standard mode operates on the development environment. You do not need to pass Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s SubmitDerivedIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitDerivedIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitDerivedIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *SubmitDerivedIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SubmitDerivedIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SubmitDerivedIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *SubmitDerivedIndexShrinkRequest) SetCommandShrink(v string) *SubmitDerivedIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *SubmitDerivedIndexShrinkRequest) SetOpTenantId(v int64) *SubmitDerivedIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *SubmitDerivedIndexShrinkRequest) SetOpUserId(v string) *SubmitDerivedIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *SubmitDerivedIndexShrinkRequest) SetProjectId(v int64) *SubmitDerivedIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *SubmitDerivedIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
