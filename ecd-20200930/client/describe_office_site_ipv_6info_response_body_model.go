// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOfficeSiteIpv6InfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIpv6Info(v *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) *DescribeOfficeSiteIpv6InfoResponseBody
	GetIpv6Info() *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info
	SetRequestId(v string) *DescribeOfficeSiteIpv6InfoResponseBody
	GetRequestId() *string
}

type DescribeOfficeSiteIpv6InfoResponseBody struct {
	// The IPv6 gateway and Internet bandwidth configurations of the office network.
	Ipv6Info *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info `json:"Ipv6Info,omitempty" xml:"Ipv6Info,omitempty" type:"Struct"`
	// The unique identifier of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeOfficeSiteIpv6InfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeOfficeSiteIpv6InfoResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeOfficeSiteIpv6InfoResponseBody) GetIpv6Info() *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info {
	return s.Ipv6Info
}

func (s *DescribeOfficeSiteIpv6InfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeOfficeSiteIpv6InfoResponseBody) SetIpv6Info(v *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) *DescribeOfficeSiteIpv6InfoResponseBody {
	s.Ipv6Info = v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoResponseBody) SetRequestId(v string) *DescribeOfficeSiteIpv6InfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoResponseBody) Validate() error {
	if s.Ipv6Info != nil {
		if err := s.Ipv6Info.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info struct {
	// The IPv6 Internet bandwidth configured for the office network.
	//
	// example:
	//
	// 2
	Bandwidth *int32 `json:"Bandwidth,omitempty" xml:"Bandwidth,omitempty"`
	// The billing method for the IPv6 Internet bandwidth.
	//
	// example:
	//
	// PayByBandwidth
	InternetChargeType *string `json:"InternetChargeType,omitempty" xml:"InternetChargeType,omitempty"`
	// The ID of the IPv6 gateway associated with the office network.
	//
	// example:
	//
	// ipv6gw-hp3rwmtmfhgis****
	Ipv6GatewayId *string `json:"Ipv6GatewayId,omitempty" xml:"Ipv6GatewayId,omitempty"`
}

func (s DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) String() string {
	return dara.Prettify(s)
}

func (s DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) GoString() string {
	return s.String()
}

func (s *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) GetBandwidth() *int32 {
	return s.Bandwidth
}

func (s *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) GetInternetChargeType() *string {
	return s.InternetChargeType
}

func (s *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) GetIpv6GatewayId() *string {
	return s.Ipv6GatewayId
}

func (s *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) SetBandwidth(v int32) *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info {
	s.Bandwidth = &v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) SetInternetChargeType(v string) *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info {
	s.InternetChargeType = &v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) SetIpv6GatewayId(v string) *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info {
	s.Ipv6GatewayId = &v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoResponseBodyIpv6Info) Validate() error {
	return dara.Validate(s)
}
