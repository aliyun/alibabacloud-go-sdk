// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyRdGlobalConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ModifyRdGlobalConfigRequest
	GetCode() *string
	SetConfig(v string) *ModifyRdGlobalConfigRequest
	GetConfig() *string
	SetSourceIp(v string) *ModifyRdGlobalConfigRequest
	GetSourceIp() *string
	SetSubCode(v string) *ModifyRdGlobalConfigRequest
	GetSubCode() *string
}

type ModifyRdGlobalConfigRequest struct {
	// The code of the global configuration item. Valid values:
	//
	// - **PropertyScheduleConfig**: the scheduled collection configuration for Asset Fingerprints.
	//
	// - **AssetRefreshConfig**: the custom refresh cycle configuration for assets.
	//
	// - **SuspiciousOverallConfig**: the proactive defense switch configuration.
	//
	// - **CommonOverallConfig**: the general global switch configuration.
	//
	// - **ClientConfSetup**: the client resource configuration.
	//
	// - **ServiceTrailStatus**: the switch for ActionTrail data delivery (service trail).
	//
	// - **PostPaidAutoBindConfig**: the automatic version binding for pay-as-you-go servers.
	//
	// This parameter is required. If you leave this parameter empty, an invalid parameter error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// ServiceTrailStatus
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The value of the configuration item. The format varies based on the Code parameter. Valid values:
	//
	// - **PropertyScheduleConfig*	- and **AssetRefreshConfig**: a JSON array string.
	//
	// - **SuspiciousOverallConfig*	- and **CommonOverallConfig**: a JSON object string that contains Type, Config, and NoTargetAsOn.
	//
	// - **ClientConfSetup**: a JSON object string that contains StrategyTag, StrategyConfig, and StrategyTagValue.
	//
	// - **ServiceTrailStatus**: a JSON object string that contains Config. Valid values for Config: on and off.
	//
	// - **PostPaidAutoBindConfig**: an integer string.
	//
	// This parameter is required. If you leave this parameter empty, an invalid parameter error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Config":"on"}
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 39.161.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The code of the child configuration item. This parameter is optional and is used together with the Code parameter to locate a global configuration record. The valid values are determined by the invoke convention.
	//
	// example:
	//
	// sub-config-demo
	SubCode *string `json:"SubCode,omitempty" xml:"SubCode,omitempty"`
}

func (s ModifyRdGlobalConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyRdGlobalConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyRdGlobalConfigRequest) GetCode() *string {
	return s.Code
}

func (s *ModifyRdGlobalConfigRequest) GetConfig() *string {
	return s.Config
}

func (s *ModifyRdGlobalConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ModifyRdGlobalConfigRequest) GetSubCode() *string {
	return s.SubCode
}

func (s *ModifyRdGlobalConfigRequest) SetCode(v string) *ModifyRdGlobalConfigRequest {
	s.Code = &v
	return s
}

func (s *ModifyRdGlobalConfigRequest) SetConfig(v string) *ModifyRdGlobalConfigRequest {
	s.Config = &v
	return s
}

func (s *ModifyRdGlobalConfigRequest) SetSourceIp(v string) *ModifyRdGlobalConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *ModifyRdGlobalConfigRequest) SetSubCode(v string) *ModifyRdGlobalConfigRequest {
	s.SubCode = &v
	return s
}

func (s *ModifyRdGlobalConfigRequest) Validate() error {
	return dara.Validate(s)
}
