// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRdGlobalConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeRdGlobalConfigRequest
	GetCode() *string
	SetSourceIp(v string) *DescribeRdGlobalConfigRequest
	GetSourceIp() *string
	SetSubCode(v string) *DescribeRdGlobalConfigRequest
	GetSubCode() *string
}

type DescribeRdGlobalConfigRequest struct {
	// The code of the global configuration item. Valid values:
	//
	// - **PropertyScheduleConfig**: the scheduled collection configuration for Asset Fingerprints.
	//
	// - **AssetRefreshConfig**: the custom cycle configuration for asset refresh.
	//
	// - **SuspiciousOverallConfig**: the proactive defense switch configuration.
	//
	// - **CommonOverallConfig**: the general global switch configuration.
	//
	// - **ClientConfSetup**: the client resource configuration.
	//
	// - **ServiceTrailStatus**: the ActionTrail data delivery (service trail) switch.
	//
	// - **PostPaidAutoBindConfig**: the automatic edition binding configuration for pay-as-you-go servers.
	//
	// This parameter is required. If this parameter is left empty, an invalid parameter error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// CommonOverallConfig
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 39.161.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The code of the child configuration item. This parameter is optional and is used together with Code to locate a global configuration record. The valid values are determined by the convention when you invoke the API.
	//
	// example:
	//
	// sub-config-demo
	SubCode *string `json:"SubCode,omitempty" xml:"SubCode,omitempty"`
}

func (s DescribeRdGlobalConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRdGlobalConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeRdGlobalConfigRequest) GetCode() *string {
	return s.Code
}

func (s *DescribeRdGlobalConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeRdGlobalConfigRequest) GetSubCode() *string {
	return s.SubCode
}

func (s *DescribeRdGlobalConfigRequest) SetCode(v string) *DescribeRdGlobalConfigRequest {
	s.Code = &v
	return s
}

func (s *DescribeRdGlobalConfigRequest) SetSourceIp(v string) *DescribeRdGlobalConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeRdGlobalConfigRequest) SetSubCode(v string) *DescribeRdGlobalConfigRequest {
	s.SubCode = &v
	return s
}

func (s *DescribeRdGlobalConfigRequest) Validate() error {
	return dara.Validate(s)
}
