// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKgWorkspaceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreateCommandShrink(v string) *CreateKgWorkspaceShrinkRequest
	GetCreateCommandShrink() *string
	SetOpTenantId(v int64) *CreateKgWorkspaceShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateKgWorkspaceShrinkRequest
	GetOpUserId() *string
}

type CreateKgWorkspaceShrinkRequest struct {
	// The request to create a knowledge graph workspace.
	//
	// This parameter is required.
	CreateCommandShrink *string `json:"CreateCommand,omitempty" xml:"CreateCommand,omitempty"`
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

func (s CreateKgWorkspaceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateKgWorkspaceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateKgWorkspaceShrinkRequest) GetCreateCommandShrink() *string {
	return s.CreateCommandShrink
}

func (s *CreateKgWorkspaceShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateKgWorkspaceShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateKgWorkspaceShrinkRequest) SetCreateCommandShrink(v string) *CreateKgWorkspaceShrinkRequest {
	s.CreateCommandShrink = &v
	return s
}

func (s *CreateKgWorkspaceShrinkRequest) SetOpTenantId(v int64) *CreateKgWorkspaceShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateKgWorkspaceShrinkRequest) SetOpUserId(v string) *CreateKgWorkspaceShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateKgWorkspaceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
