// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyResourceOwnershipUniqueResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *VerifyResourceOwnershipUniqueResponseBody
	GetRequestId() *string
	SetResources(v []*VerifyResourceOwnershipUniqueResponseBodyResources) *VerifyResourceOwnershipUniqueResponseBody
	GetResources() []*VerifyResourceOwnershipUniqueResponseBodyResources
}

type VerifyResourceOwnershipUniqueResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of resources in the resource ownership check results.
	Resources []*VerifyResourceOwnershipUniqueResponseBodyResources `json:"Resources,omitempty" xml:"Resources,omitempty" type:"Repeated"`
}

func (s VerifyResourceOwnershipUniqueResponseBody) String() string {
	return dara.Prettify(s)
}

func (s VerifyResourceOwnershipUniqueResponseBody) GoString() string {
	return s.String()
}

func (s *VerifyResourceOwnershipUniqueResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *VerifyResourceOwnershipUniqueResponseBody) GetResources() []*VerifyResourceOwnershipUniqueResponseBodyResources {
	return s.Resources
}

func (s *VerifyResourceOwnershipUniqueResponseBody) SetRequestId(v string) *VerifyResourceOwnershipUniqueResponseBody {
	s.RequestId = &v
	return s
}

func (s *VerifyResourceOwnershipUniqueResponseBody) SetResources(v []*VerifyResourceOwnershipUniqueResponseBodyResources) *VerifyResourceOwnershipUniqueResponseBody {
	s.Resources = v
	return s
}

func (s *VerifyResourceOwnershipUniqueResponseBody) Validate() error {
	if s.Resources != nil {
		for _, item := range s.Resources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type VerifyResourceOwnershipUniqueResponseBodyResources struct {
	// The region where the resource is located.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The ID of the resource.
	//
	// example:
	//
	// ecd-0jl0dwz61hn59tto****
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The name of the resource.
	//
	// example:
	//
	// R&D Department Office Network
	ResourceName *string `json:"ResourceName,omitempty" xml:"ResourceName,omitempty"`
}

func (s VerifyResourceOwnershipUniqueResponseBodyResources) String() string {
	return dara.Prettify(s)
}

func (s VerifyResourceOwnershipUniqueResponseBodyResources) GoString() string {
	return s.String()
}

func (s *VerifyResourceOwnershipUniqueResponseBodyResources) GetRegion() *string {
	return s.Region
}

func (s *VerifyResourceOwnershipUniqueResponseBodyResources) GetResourceId() *string {
	return s.ResourceId
}

func (s *VerifyResourceOwnershipUniqueResponseBodyResources) GetResourceName() *string {
	return s.ResourceName
}

func (s *VerifyResourceOwnershipUniqueResponseBodyResources) SetRegion(v string) *VerifyResourceOwnershipUniqueResponseBodyResources {
	s.Region = &v
	return s
}

func (s *VerifyResourceOwnershipUniqueResponseBodyResources) SetResourceId(v string) *VerifyResourceOwnershipUniqueResponseBodyResources {
	s.ResourceId = &v
	return s
}

func (s *VerifyResourceOwnershipUniqueResponseBodyResources) SetResourceName(v string) *VerifyResourceOwnershipUniqueResponseBodyResources {
	s.ResourceName = &v
	return s
}

func (s *VerifyResourceOwnershipUniqueResponseBodyResources) Validate() error {
	return dara.Validate(s)
}
