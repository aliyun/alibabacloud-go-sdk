// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWafSourceIpSegmentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIpV6s(v string) *DescribeWafSourceIpSegmentResponseBody
	GetIpV6s() *string
	SetIps(v string) *DescribeWafSourceIpSegmentResponseBody
	GetIps() *string
	SetRequestId(v string) *DescribeWafSourceIpSegmentResponseBody
	GetRequestId() *string
}

type DescribeWafSourceIpSegmentResponseBody struct {
	// The list of CIDR blocks of back-to-origin IP addresses used by IPv6 protection clusters.
	//
	// example:
	//
	// 39.XXX.XXX.0/24,……,2408:400a:XXXX:XXXX::/56
	IpV6s *string `json:"IpV6s,omitempty" xml:"IpV6s,omitempty"`
	// The list of CIDR blocks of back-to-origin IP addresses used by IPv4 protection clusters.
	//
	// example:
	//
	// 47.XXX.XXX.192/26,……,47.XXX.XXX.0/24
	Ips *string `json:"Ips,omitempty" xml:"Ips,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// AB2F5E31-EE96-4FD7-9560-45FF****77FF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeWafSourceIpSegmentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeWafSourceIpSegmentResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeWafSourceIpSegmentResponseBody) GetIpV6s() *string {
	return s.IpV6s
}

func (s *DescribeWafSourceIpSegmentResponseBody) GetIps() *string {
	return s.Ips
}

func (s *DescribeWafSourceIpSegmentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeWafSourceIpSegmentResponseBody) SetIpV6s(v string) *DescribeWafSourceIpSegmentResponseBody {
	s.IpV6s = &v
	return s
}

func (s *DescribeWafSourceIpSegmentResponseBody) SetIps(v string) *DescribeWafSourceIpSegmentResponseBody {
	s.Ips = &v
	return s
}

func (s *DescribeWafSourceIpSegmentResponseBody) SetRequestId(v string) *DescribeWafSourceIpSegmentResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeWafSourceIpSegmentResponseBody) Validate() error {
	return dara.Validate(s)
}
