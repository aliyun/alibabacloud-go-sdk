// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConsumerAccessOverviewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *GetConsumerAccessOverviewRequest
	GetGatewayId() *string
	SetIncludeModelConcurrency(v bool) *GetConsumerAccessOverviewRequest
	GetIncludeModelConcurrency() *bool
	SetIncludeModelRpm(v bool) *GetConsumerAccessOverviewRequest
	GetIncludeModelRpm() *bool
	SetIncludeModelTpm(v bool) *GetConsumerAccessOverviewRequest
	GetIncludeModelTpm() *bool
}

type GetConsumerAccessOverviewRequest struct {
	// The instance ID of the target AI gateway. Quotas and resources are isolated by instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-123456
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// Specifies whether to query the model concurrency limits. Default value: false. When set to true, modelConcurrencyLimits is returned for dedicated instances.
	//
	// example:
	//
	// true
	IncludeModelConcurrency *bool `json:"includeModelConcurrency,omitempty" xml:"includeModelConcurrency,omitempty"`
	// Specifies whether to also query the model RPM limits. Default value: false. If set to true, modelRpmLimits is returned for dedicated instances.
	//
	// example:
	//
	// true
	IncludeModelRpm *bool `json:"includeModelRpm,omitempty" xml:"includeModelRpm,omitempty"`
	// Specifies whether to also query the model TPM limits. Default value: false. If set to true, modelTpmLimits is returned for dedicated instances.
	//
	// example:
	//
	// true
	IncludeModelTpm *bool `json:"includeModelTpm,omitempty" xml:"includeModelTpm,omitempty"`
}

func (s GetConsumerAccessOverviewRequest) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewRequest) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetConsumerAccessOverviewRequest) GetIncludeModelConcurrency() *bool {
	return s.IncludeModelConcurrency
}

func (s *GetConsumerAccessOverviewRequest) GetIncludeModelRpm() *bool {
	return s.IncludeModelRpm
}

func (s *GetConsumerAccessOverviewRequest) GetIncludeModelTpm() *bool {
	return s.IncludeModelTpm
}

func (s *GetConsumerAccessOverviewRequest) SetGatewayId(v string) *GetConsumerAccessOverviewRequest {
	s.GatewayId = &v
	return s
}

func (s *GetConsumerAccessOverviewRequest) SetIncludeModelConcurrency(v bool) *GetConsumerAccessOverviewRequest {
	s.IncludeModelConcurrency = &v
	return s
}

func (s *GetConsumerAccessOverviewRequest) SetIncludeModelRpm(v bool) *GetConsumerAccessOverviewRequest {
	s.IncludeModelRpm = &v
	return s
}

func (s *GetConsumerAccessOverviewRequest) SetIncludeModelTpm(v bool) *GetConsumerAccessOverviewRequest {
	s.IncludeModelTpm = &v
	return s
}

func (s *GetConsumerAccessOverviewRequest) Validate() error {
	return dara.Validate(s)
}
