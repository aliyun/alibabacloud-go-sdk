// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineDerivedIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *OfflineDerivedIndexShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *OfflineDerivedIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *OfflineDerivedIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *OfflineDerivedIndexShrinkRequest
	GetProjectId() *int64
}

type OfflineDerivedIndexShrinkRequest struct {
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
	// The ID of the operation user.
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

func (s OfflineDerivedIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineDerivedIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *OfflineDerivedIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *OfflineDerivedIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *OfflineDerivedIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *OfflineDerivedIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *OfflineDerivedIndexShrinkRequest) SetCommandShrink(v string) *OfflineDerivedIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *OfflineDerivedIndexShrinkRequest) SetOpTenantId(v int64) *OfflineDerivedIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *OfflineDerivedIndexShrinkRequest) SetOpUserId(v string) *OfflineDerivedIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *OfflineDerivedIndexShrinkRequest) SetProjectId(v int64) *OfflineDerivedIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *OfflineDerivedIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
