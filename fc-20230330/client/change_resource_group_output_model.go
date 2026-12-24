// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeResourceGroupOutput interface {
	dara.Model
	String() string
	GoString() string
	SetNewResourceGroupId(v string) *ChangeResourceGroupOutput
	GetNewResourceGroupId() *string
	SetOldResourceGroupId(v string) *ChangeResourceGroupOutput
	GetOldResourceGroupId() *string
	SetResourceId(v string) *ChangeResourceGroupOutput
	GetResourceId() *string
}

type ChangeResourceGroupOutput struct {
	// The ID of the new resource group.
	//
	// example:
	//
	// rg-aek0example0abc0d
	NewResourceGroupId *string `json:"NewResourceGroupId,omitempty" xml:"NewResourceGroupId,omitempty"`
	// The ID of the original resource group.
	//
	// example:
	//
	// rg-aek0example0abc0d
	OldResourceGroupId *string `json:"OldResourceGroupId,omitempty" xml:"OldResourceGroupId,omitempty"`
	// The ID of the resource whose resource group is changed.
	//
	// example:
	//
	// example-function-one
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
}

func (s ChangeResourceGroupOutput) String() string {
	return dara.Prettify(s)
}

func (s ChangeResourceGroupOutput) GoString() string {
	return s.String()
}

func (s *ChangeResourceGroupOutput) GetNewResourceGroupId() *string {
	return s.NewResourceGroupId
}

func (s *ChangeResourceGroupOutput) GetOldResourceGroupId() *string {
	return s.OldResourceGroupId
}

func (s *ChangeResourceGroupOutput) GetResourceId() *string {
	return s.ResourceId
}

func (s *ChangeResourceGroupOutput) SetNewResourceGroupId(v string) *ChangeResourceGroupOutput {
	s.NewResourceGroupId = &v
	return s
}

func (s *ChangeResourceGroupOutput) SetOldResourceGroupId(v string) *ChangeResourceGroupOutput {
	s.OldResourceGroupId = &v
	return s
}

func (s *ChangeResourceGroupOutput) SetResourceId(v string) *ChangeResourceGroupOutput {
	s.ResourceId = &v
	return s
}

func (s *ChangeResourceGroupOutput) Validate() error {
	return dara.Validate(s)
}
