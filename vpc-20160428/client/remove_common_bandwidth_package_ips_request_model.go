// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCommonBandwidthPackageIpsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBandwidthPackageId(v string) *RemoveCommonBandwidthPackageIpsRequest
	GetBandwidthPackageId() *string
	SetClientToken(v string) *RemoveCommonBandwidthPackageIpsRequest
	GetClientToken() *string
	SetIpInstanceIds(v []*string) *RemoveCommonBandwidthPackageIpsRequest
	GetIpInstanceIds() []*string
	SetIpType(v string) *RemoveCommonBandwidthPackageIpsRequest
	GetIpType() *string
	SetRegionId(v string) *RemoveCommonBandwidthPackageIpsRequest
	GetRegionId() *string
}

type RemoveCommonBandwidthPackageIpsRequest struct {
	// The ID of the Internet Shared Bandwidth instance from which you want to remove public IP addresses.
	//
	// This parameter is required.
	//
	// example:
	//
	// cbwp-2ze2ic1xd2qeqk145****
	BandwidthPackageId *string `json:"BandwidthPackageId,omitempty" xml:"BandwidthPackageId,omitempty"`
	// The client token that is used to ensure idempotence. To retry a request, use the same ClientToken. To send a different request, use a different ClientToken.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The list of IDs of the public IP resource instances to be removed. You can specify up to 10 IDs in each request, and all IDs must correspond to the same resource type specified by IpType.
	//
	// This parameter is required.
	IpInstanceIds []*string `json:"IpInstanceIds,omitempty" xml:"IpInstanceIds,omitempty" type:"Repeated"`
	// The type of the public IP resource to be removed. Valid values:
	//
	// - EIP (default): elastic IP address.
	//
	// - VpcIpv6: VPC IPv6 address.
	//
	// example:
	//
	// EIP
	IpType *string `json:"IpType,omitempty" xml:"IpType,omitempty"`
	// The region ID of the Internet Shared Bandwidth instance. You can call the DescribeRegions operation to query region IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s RemoveCommonBandwidthPackageIpsRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveCommonBandwidthPackageIpsRequest) GoString() string {
	return s.String()
}

func (s *RemoveCommonBandwidthPackageIpsRequest) GetBandwidthPackageId() *string {
	return s.BandwidthPackageId
}

func (s *RemoveCommonBandwidthPackageIpsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RemoveCommonBandwidthPackageIpsRequest) GetIpInstanceIds() []*string {
	return s.IpInstanceIds
}

func (s *RemoveCommonBandwidthPackageIpsRequest) GetIpType() *string {
	return s.IpType
}

func (s *RemoveCommonBandwidthPackageIpsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RemoveCommonBandwidthPackageIpsRequest) SetBandwidthPackageId(v string) *RemoveCommonBandwidthPackageIpsRequest {
	s.BandwidthPackageId = &v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsRequest) SetClientToken(v string) *RemoveCommonBandwidthPackageIpsRequest {
	s.ClientToken = &v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsRequest) SetIpInstanceIds(v []*string) *RemoveCommonBandwidthPackageIpsRequest {
	s.IpInstanceIds = v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsRequest) SetIpType(v string) *RemoveCommonBandwidthPackageIpsRequest {
	s.IpType = &v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsRequest) SetRegionId(v string) *RemoveCommonBandwidthPackageIpsRequest {
	s.RegionId = &v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsRequest) Validate() error {
	return dara.Validate(s)
}
