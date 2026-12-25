// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayADInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayADInfoResponseBody
	GetCode() *string
	SetDomainName(v string) *DescribeGatewayADInfoResponseBody
	GetDomainName() *string
	SetIsEnabled(v bool) *DescribeGatewayADInfoResponseBody
	GetIsEnabled() *bool
	SetMessage(v string) *DescribeGatewayADInfoResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayADInfoResponseBody
	GetRequestId() *string
	SetServerIp(v string) *DescribeGatewayADInfoResponseBody
	GetServerIp() *string
	SetSuccess(v bool) *DescribeGatewayADInfoResponseBody
	GetSuccess() *bool
	SetUsername(v string) *DescribeGatewayADInfoResponseBody
	GetUsername() *string
}

type DescribeGatewayADInfoResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The domain name used to connect to the AD server.
	//
	// example:
	//
	// ad.aliyundoc.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// Indicates whether the AD server is enabled. Valid values:
	//
	// - true: The AD server is enabled.
	//
	// - false: The AD server is disabled.
	//
	// example:
	//
	// true
	IsEnabled *bool `json:"IsEnabled,omitempty" xml:"IsEnabled,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// BB2D3121-8271-5DD7-9957-D52433FF****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The IP address of the AD server.
	//
	// example:
	//
	// `47.101.**.**`*
	ServerIp *string `json:"ServerIp,omitempty" xml:"ServerIp,omitempty"`
	// The call result. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The domain administrator username.
	//
	// example:
	//
	// administrator
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s DescribeGatewayADInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayADInfoResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayADInfoResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayADInfoResponseBody) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeGatewayADInfoResponseBody) GetIsEnabled() *bool {
	return s.IsEnabled
}

func (s *DescribeGatewayADInfoResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayADInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayADInfoResponseBody) GetServerIp() *string {
	return s.ServerIp
}

func (s *DescribeGatewayADInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayADInfoResponseBody) GetUsername() *string {
	return s.Username
}

func (s *DescribeGatewayADInfoResponseBody) SetCode(v string) *DescribeGatewayADInfoResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayADInfoResponseBody) SetDomainName(v string) *DescribeGatewayADInfoResponseBody {
	s.DomainName = &v
	return s
}

func (s *DescribeGatewayADInfoResponseBody) SetIsEnabled(v bool) *DescribeGatewayADInfoResponseBody {
	s.IsEnabled = &v
	return s
}

func (s *DescribeGatewayADInfoResponseBody) SetMessage(v string) *DescribeGatewayADInfoResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayADInfoResponseBody) SetRequestId(v string) *DescribeGatewayADInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayADInfoResponseBody) SetServerIp(v string) *DescribeGatewayADInfoResponseBody {
	s.ServerIp = &v
	return s
}

func (s *DescribeGatewayADInfoResponseBody) SetSuccess(v bool) *DescribeGatewayADInfoResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayADInfoResponseBody) SetUsername(v string) *DescribeGatewayADInfoResponseBody {
	s.Username = &v
	return s
}

func (s *DescribeGatewayADInfoResponseBody) Validate() error {
	return dara.Validate(s)
}
