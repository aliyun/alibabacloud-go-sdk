// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayDNSResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayDNSResponseBody
	GetCode() *string
	SetDnsServer(v string) *DescribeGatewayDNSResponseBody
	GetDnsServer() *string
	SetMessage(v string) *DescribeGatewayDNSResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayDNSResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayDNSResponseBody
	GetSuccess() *bool
}

type DescribeGatewayDNSResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The list of the IP addresses of the DNS servers. The IP addresses are separated by commas.
	//
	// example:
	//
	// 100.100.2.136,100.100.2.188
	DnsServer *string `json:"DnsServer,omitempty" xml:"DnsServer,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 89398CFB-4EB6-4C7E-BB3C-EF213AC8FA50
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewayDNSResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayDNSResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayDNSResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayDNSResponseBody) GetDnsServer() *string {
	return s.DnsServer
}

func (s *DescribeGatewayDNSResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayDNSResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayDNSResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayDNSResponseBody) SetCode(v string) *DescribeGatewayDNSResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayDNSResponseBody) SetDnsServer(v string) *DescribeGatewayDNSResponseBody {
	s.DnsServer = &v
	return s
}

func (s *DescribeGatewayDNSResponseBody) SetMessage(v string) *DescribeGatewayDNSResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayDNSResponseBody) SetRequestId(v string) *DescribeGatewayDNSResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayDNSResponseBody) SetSuccess(v bool) *DescribeGatewayDNSResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayDNSResponseBody) Validate() error {
	return dara.Validate(s)
}
