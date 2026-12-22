// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateRowPermissionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *UpdateRowPermissionShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateRowPermissionShrinkRequest
	GetOpUserId() *string
	SetUpdateRowPermissionCommandShrink(v string) *UpdateRowPermissionShrinkRequest
	GetUpdateRowPermissionCommandShrink() *string
}

type UpdateRowPermissionShrinkRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The request command.
	//
	// This parameter is required.
	UpdateRowPermissionCommandShrink *string `json:"UpdateRowPermissionCommand,omitempty" xml:"UpdateRowPermissionCommand,omitempty"`
}

func (s UpdateRowPermissionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateRowPermissionShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateRowPermissionShrinkRequest) GetUpdateRowPermissionCommandShrink() *string {
	return s.UpdateRowPermissionCommandShrink
}

func (s *UpdateRowPermissionShrinkRequest) SetOpTenantId(v int64) *UpdateRowPermissionShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateRowPermissionShrinkRequest) SetOpUserId(v string) *UpdateRowPermissionShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateRowPermissionShrinkRequest) SetUpdateRowPermissionCommandShrink(v string) *UpdateRowPermissionShrinkRequest {
	s.UpdateRowPermissionCommandShrink = &v
	return s
}

func (s *UpdateRowPermissionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
