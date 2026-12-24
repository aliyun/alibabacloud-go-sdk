// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeResourceGroupInput interface {
	dara.Model
	String() string
	GoString() string
	SetNewResourceGroupId(v string) *ChangeResourceGroupInput
	GetNewResourceGroupId() *string
	SetResourceId(v string) *ChangeResourceGroupInput
	GetResourceId() *string
	SetResourceType(v string) *ChangeResourceGroupInput
	GetResourceType() *string
}

type ChangeResourceGroupInput struct {
	// The ID of the new resource group.
	//
	// example:
	//
	// rg-fxs0eyvcvb9s8ne
	NewResourceGroupId *string `json:"NewResourceGroupId,omitempty" xml:"NewResourceGroupId,omitempty"`
	// The ID of the resource to be transferred.
	//
	// example:
	//
	// mpsttet-pkuwg0-gj-up-3634676511
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The name of the resource type. For functions in Function Compute 3.0, the resource type is ALIYUN::FC::FUNCTION, which can be abbreviated as function.
	//
	// example:
	//
	// function
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
}

func (s ChangeResourceGroupInput) String() string {
	return dara.Prettify(s)
}

func (s ChangeResourceGroupInput) GoString() string {
	return s.String()
}

func (s *ChangeResourceGroupInput) GetNewResourceGroupId() *string {
	return s.NewResourceGroupId
}

func (s *ChangeResourceGroupInput) GetResourceId() *string {
	return s.ResourceId
}

func (s *ChangeResourceGroupInput) GetResourceType() *string {
	return s.ResourceType
}

func (s *ChangeResourceGroupInput) SetNewResourceGroupId(v string) *ChangeResourceGroupInput {
	s.NewResourceGroupId = &v
	return s
}

func (s *ChangeResourceGroupInput) SetResourceId(v string) *ChangeResourceGroupInput {
	s.ResourceId = &v
	return s
}

func (s *ChangeResourceGroupInput) SetResourceType(v string) *ChangeResourceGroupInput {
	s.ResourceType = &v
	return s
}

func (s *ChangeResourceGroupInput) Validate() error {
	return dara.Validate(s)
}
