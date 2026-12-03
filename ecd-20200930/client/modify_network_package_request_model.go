// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyNetworkPackageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBandwidth(v int32) *ModifyNetworkPackageRequest
	GetBandwidth() *int32
	SetNetworkPackageId(v string) *ModifyNetworkPackageRequest
	GetNetworkPackageId() *string
	SetRegionId(v string) *ModifyNetworkPackageRequest
	GetRegionId() *string
}

type ModifyNetworkPackageRequest struct {
	// The peak public network bandwidth. Unit: Mbit/s.
	//
	// If the type is PayByTraffic, Internet bandwidth range is 10 to 200.
	//
	// If the type is PayByBandwidth, Internet bandwidth range is 10 to 1000.
	//
	// example:
	//
	// 20
	Bandwidth *int32 `json:"Bandwidth,omitempty" xml:"Bandwidth,omitempty"`
	// The ID of the Internet access package.
	//
	// This parameter is required.
	//
	// example:
	//
	// np-amtp8e8q1o9e4****
	NetworkPackageId *string `json:"NetworkPackageId,omitempty" xml:"NetworkPackageId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyNetworkPackageRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyNetworkPackageRequest) GoString() string {
	return s.String()
}

func (s *ModifyNetworkPackageRequest) GetBandwidth() *int32 {
	return s.Bandwidth
}

func (s *ModifyNetworkPackageRequest) GetNetworkPackageId() *string {
	return s.NetworkPackageId
}

func (s *ModifyNetworkPackageRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyNetworkPackageRequest) SetBandwidth(v int32) *ModifyNetworkPackageRequest {
	s.Bandwidth = &v
	return s
}

func (s *ModifyNetworkPackageRequest) SetNetworkPackageId(v string) *ModifyNetworkPackageRequest {
	s.NetworkPackageId = &v
	return s
}

func (s *ModifyNetworkPackageRequest) SetRegionId(v string) *ModifyNetworkPackageRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyNetworkPackageRequest) Validate() error {
	return dara.Validate(s)
}
