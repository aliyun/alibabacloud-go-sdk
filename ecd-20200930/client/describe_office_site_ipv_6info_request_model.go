// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOfficeSiteIpv6InfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOfficeSiteId(v string) *DescribeOfficeSiteIpv6InfoRequest
	GetOfficeSiteId() *string
	SetRegionId(v string) *DescribeOfficeSiteIpv6InfoRequest
	GetRegionId() *string
}

type DescribeOfficeSiteIpv6InfoRequest struct {
	// The office network ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou+dir-803704****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeOfficeSiteIpv6InfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeOfficeSiteIpv6InfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeOfficeSiteIpv6InfoRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *DescribeOfficeSiteIpv6InfoRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeOfficeSiteIpv6InfoRequest) SetOfficeSiteId(v string) *DescribeOfficeSiteIpv6InfoRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoRequest) SetRegionId(v string) *DescribeOfficeSiteIpv6InfoRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoRequest) Validate() error {
	return dara.Validate(s)
}
