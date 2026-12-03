// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyResourceOwnershipUniqueRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *VerifyResourceOwnershipUniqueRequest
	GetBusinessChannel() *string
	SetResourceGroupIds(v []*string) *VerifyResourceOwnershipUniqueRequest
	GetResourceGroupIds() []*string
}

type VerifyResourceOwnershipUniqueRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of Wuying resource group IDs for which to check resource ownership.
	ResourceGroupIds []*string `json:"ResourceGroupIds,omitempty" xml:"ResourceGroupIds,omitempty" type:"Repeated"`
}

func (s VerifyResourceOwnershipUniqueRequest) String() string {
	return dara.Prettify(s)
}

func (s VerifyResourceOwnershipUniqueRequest) GoString() string {
	return s.String()
}

func (s *VerifyResourceOwnershipUniqueRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *VerifyResourceOwnershipUniqueRequest) GetResourceGroupIds() []*string {
	return s.ResourceGroupIds
}

func (s *VerifyResourceOwnershipUniqueRequest) SetBusinessChannel(v string) *VerifyResourceOwnershipUniqueRequest {
	s.BusinessChannel = &v
	return s
}

func (s *VerifyResourceOwnershipUniqueRequest) SetResourceGroupIds(v []*string) *VerifyResourceOwnershipUniqueRequest {
	s.ResourceGroupIds = v
	return s
}

func (s *VerifyResourceOwnershipUniqueRequest) Validate() error {
	return dara.Validate(s)
}
