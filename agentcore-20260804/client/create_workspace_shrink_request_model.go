// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CreateWorkspaceShrinkRequest
	GetBodyShrink() *string
	SetClientToken(v string) *CreateWorkspaceShrinkRequest
	GetClientToken() *string
	SetRegionId(v string) *CreateWorkspaceShrinkRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateWorkspaceShrinkRequest
	GetResourceGroupId() *string
}

type CreateWorkspaceShrinkRequest struct {
	// The request body for creating a workspace.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// The client idempotency token.
	//
	// example:
	//
	// workspace-create-20260805-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The ID of the region where the workspace is located.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// Specifies the resource group to which the workspace belongs when it is created. If this parameter is omitted, the default resource group of the account is used.
	//
	// example:
	//
	// rg-acfm1234567890
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
}

func (s CreateWorkspaceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CreateWorkspaceShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateWorkspaceShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateWorkspaceShrinkRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateWorkspaceShrinkRequest) SetBodyShrink(v string) *CreateWorkspaceShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetClientToken(v string) *CreateWorkspaceShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetRegionId(v string) *CreateWorkspaceShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetResourceGroupId(v string) *CreateWorkspaceShrinkRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
