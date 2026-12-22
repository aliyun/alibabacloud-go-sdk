// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDerivedIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *DeleteDerivedIndexShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *DeleteDerivedIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteDerivedIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *DeleteDerivedIndexShrinkRequest
	GetProjectId() *int64
}

type DeleteDerivedIndexShrinkRequest struct {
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
	// Required. The positive integer ID of the target project. All derived metrics must belong to this project. Basic mode operates on the production environment, and standard mode operates on the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteDerivedIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDerivedIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *DeleteDerivedIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *DeleteDerivedIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteDerivedIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteDerivedIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteDerivedIndexShrinkRequest) SetCommandShrink(v string) *DeleteDerivedIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *DeleteDerivedIndexShrinkRequest) SetOpTenantId(v int64) *DeleteDerivedIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteDerivedIndexShrinkRequest) SetOpUserId(v string) *DeleteDerivedIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteDerivedIndexShrinkRequest) SetProjectId(v int64) *DeleteDerivedIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteDerivedIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
