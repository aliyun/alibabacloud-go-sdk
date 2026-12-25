// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBSecurityStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewaySMBSecurityStrategyResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewaySMBSecurityStrategyResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewaySMBSecurityStrategyResponseBody
	GetRequestId() *string
	SetSecurityStrategy(v string) *DescribeGatewaySMBSecurityStrategyResponseBody
	GetSecurityStrategy() *string
	SetSmbEncryptStrategy(v string) *DescribeGatewaySMBSecurityStrategyResponseBody
	GetSmbEncryptStrategy() *string
	SetSuccess(v bool) *DescribeGatewaySMBSecurityStrategyResponseBody
	GetSuccess() *bool
}

type DescribeGatewaySMBSecurityStrategyResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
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
	// 395B1136-982E-4F95-BDCE-7323FFEF499E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The security level. Valid values:
	//
	// - ClientNegotiated: Client negotiation.
	//
	// - EnforceSigning: Enforced signing.
	//
	// example:
	//
	// ClientNegotiated
	SecurityStrategy *string `json:"SecurityStrategy,omitempty" xml:"SecurityStrategy,omitempty"`
	// The SMB encryption level. Valid values:
	//
	// - ClientNegotiated: Client negotiation.
	//
	// - EnforceEncryption: Enforced encryption (AES-128-CCM).
	//
	// example:
	//
	// ClientNegotiated
	SmbEncryptStrategy *string `json:"SmbEncryptStrategy,omitempty" xml:"SmbEncryptStrategy,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: Successful.
	//
	// - false: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewaySMBSecurityStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBSecurityStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) GetSecurityStrategy() *string {
	return s.SecurityStrategy
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) GetSmbEncryptStrategy() *string {
	return s.SmbEncryptStrategy
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) SetCode(v string) *DescribeGatewaySMBSecurityStrategyResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) SetMessage(v string) *DescribeGatewaySMBSecurityStrategyResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) SetRequestId(v string) *DescribeGatewaySMBSecurityStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) SetSecurityStrategy(v string) *DescribeGatewaySMBSecurityStrategyResponseBody {
	s.SecurityStrategy = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) SetSmbEncryptStrategy(v string) *DescribeGatewaySMBSecurityStrategyResponseBody {
	s.SmbEncryptStrategy = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) SetSuccess(v bool) *DescribeGatewaySMBSecurityStrategyResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponseBody) Validate() error {
	return dara.Validate(s)
}
