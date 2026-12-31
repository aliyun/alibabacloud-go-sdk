// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteManageTableShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeleteCommandShrink(v string) *DeleteManageTableShrinkRequest
	GetDeleteCommandShrink() *string
	SetOpTenantId(v int64) *DeleteManageTableShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteManageTableShrinkRequest
	GetOpUserId() *string
	SetProjectId(v string) *DeleteManageTableShrinkRequest
	GetProjectId() *string
}

type DeleteManageTableShrinkRequest struct {
	// The table deletion command.
	DeleteCommandShrink *string `json:"DeleteCommand,omitempty" xml:"DeleteCommand,omitempty"`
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
	// The project ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1231
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteManageTableShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteManageTableShrinkRequest) GoString() string {
	return s.String()
}

func (s *DeleteManageTableShrinkRequest) GetDeleteCommandShrink() *string {
	return s.DeleteCommandShrink
}

func (s *DeleteManageTableShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteManageTableShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteManageTableShrinkRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *DeleteManageTableShrinkRequest) SetDeleteCommandShrink(v string) *DeleteManageTableShrinkRequest {
	s.DeleteCommandShrink = &v
	return s
}

func (s *DeleteManageTableShrinkRequest) SetOpTenantId(v int64) *DeleteManageTableShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteManageTableShrinkRequest) SetOpUserId(v string) *DeleteManageTableShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteManageTableShrinkRequest) SetProjectId(v string) *DeleteManageTableShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteManageTableShrinkRequest) Validate() error {
	return dara.Validate(s)
}
