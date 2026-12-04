// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDedicatedIpPoolUpdateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBuyResourceIds(v string) *DedicatedIpPoolUpdateRequest
	GetBuyResourceIds() *string
	SetId(v string) *DedicatedIpPoolUpdateRequest
	GetId() *string
	SetUpdateResource(v bool) *DedicatedIpPoolUpdateRequest
	GetUpdateResource() *bool
}

type DedicatedIpPoolUpdateRequest struct {
	// Instance IDs of the purchased IP instances. Separate multiple IDs with commas. Instance IDs are returned by the DedicatedIpNonePoolList operation.
	//
	// example:
	//
	// dmipsg15cdc5517xxxxxx696b25f47xxx86271,dmipsg15cdc5517xxxxxx696b25f47xxx86272
	BuyResourceIds *string `json:"BuyResourceIds,omitempty" xml:"BuyResourceIds,omitempty"`
	// The ID of the IP address pool.
	//
	// example:
	//
	// 55xxxcff-ff22-4c00-854b-8997xxxxxx3a
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether to update the associated IP addresses. Set the value to true.
	//
	// example:
	//
	// true
	UpdateResource *bool `json:"UpdateResource,omitempty" xml:"UpdateResource,omitempty"`
}

func (s DedicatedIpPoolUpdateRequest) String() string {
	return dara.Prettify(s)
}

func (s DedicatedIpPoolUpdateRequest) GoString() string {
	return s.String()
}

func (s *DedicatedIpPoolUpdateRequest) GetBuyResourceIds() *string {
	return s.BuyResourceIds
}

func (s *DedicatedIpPoolUpdateRequest) GetId() *string {
	return s.Id
}

func (s *DedicatedIpPoolUpdateRequest) GetUpdateResource() *bool {
	return s.UpdateResource
}

func (s *DedicatedIpPoolUpdateRequest) SetBuyResourceIds(v string) *DedicatedIpPoolUpdateRequest {
	s.BuyResourceIds = &v
	return s
}

func (s *DedicatedIpPoolUpdateRequest) SetId(v string) *DedicatedIpPoolUpdateRequest {
	s.Id = &v
	return s
}

func (s *DedicatedIpPoolUpdateRequest) SetUpdateResource(v bool) *DedicatedIpPoolUpdateRequest {
	s.UpdateResource = &v
	return s
}

func (s *DedicatedIpPoolUpdateRequest) Validate() error {
	return dara.Validate(s)
}
