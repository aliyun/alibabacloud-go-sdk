// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConnectorProperties interface {
	dara.Model
	String() string
	GoString() string
	SetChannelType(v string) *ConnectorProperties
	GetChannelType() *string
	SetDryRunRequestBody(v string) *ConnectorProperties
	GetDryRunRequestBody() *string
	SetMaxRetries(v string) *ConnectorProperties
	GetMaxRetries() *string
	SetModelList(v string) *ConnectorProperties
	GetModelList() *string
	SetNetwork(v string) *ConnectorProperties
	GetNetwork() *string
	SetProtocol(v string) *ConnectorProperties
	GetProtocol() *string
	SetQpsLimit(v string) *ConnectorProperties
	GetQpsLimit() *string
	SetRegion(v string) *ConnectorProperties
	GetRegion() *string
	SetResponseBodyPath(v string) *ConnectorProperties
	GetResponseBodyPath() *string
	SetSecurityGroupId(v string) *ConnectorProperties
	GetSecurityGroupId() *string
	SetTimeoutMs(v string) *ConnectorProperties
	GetTimeoutMs() *string
	SetVSwitchId(v string) *ConnectorProperties
	GetVSwitchId() *string
	SetVpcId(v string) *ConnectorProperties
	GetVpcId() *string
}

type ConnectorProperties struct {
	// The channel type. Valid values: custom, apig. This parameter is optional for model_service. Default value: custom.
	//
	// example:
	//
	// custom
	ChannelType *string `json:"channelType,omitempty" xml:"channelType,omitempty"`
	// The sample request body provided by the user to verify endpoint connectivity. This parameter is required when dryRun is set to All and type is set to agent_app, and is not persisted.
	//
	// example:
	//
	// {"input":"Hello"}
	DryRunRequestBody *string `json:"dryRunRequestBody,omitempty" xml:"dryRunRequestBody,omitempty"`
	// The number of retry attempts to invoke the dial test registration service after a service invocation has failed. Valid values: 0 to 10. Default value: 3.
	//
	// example:
	//
	// 3
	MaxRetries *string `json:"maxRetries,omitempty" xml:"maxRetries,omitempty"`
	// The supported model list in comma-separated format. This parameter is required for model_service.
	//
	// example:
	//
	// qwen-max
	ModelList *string `json:"modelList,omitempty" xml:"modelList,omitempty"`
	// The network type. Valid values: internet, aliyun-vpc.
	//
	// example:
	//
	// internet
	Network *string `json:"network,omitempty" xml:"network,omitempty"`
	// The protocol type. Valid values: openai, openai-compatible, anthropic. This parameter is required for model_service.
	//
	// example:
	//
	// openai-compatible
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The QPS limit for the dial test registration service. A value of 0 indicates no throttling. Otherwise, valid values are 0.1 to 1000. Default value: 20 for agent_app and 100 for model_service.
	//
	// example:
	//
	// 20
	QpsLimit *string `json:"qpsLimit,omitempty" xml:"qpsLimit,omitempty"`
	// The region. This parameter is required when the network type is aliyun-vpc.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The JSON Path extraction path for the response body. This parameter is optional for agent_app.
	//
	// example:
	//
	// $.choices[0].message.content
	ResponseBodyPath *string `json:"responseBodyPath,omitempty" xml:"responseBodyPath,omitempty"`
	// The security group ID. This parameter is optional for agent_app.
	//
	// example:
	//
	// sg-bp1fg655nh68xyz9****
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The timeout for a single call in milliseconds. Valid values: 1000 to 1800000. Default value: 300000.
	//
	// example:
	//
	// 30000
	TimeoutMs *string `json:"timeoutMs,omitempty" xml:"timeoutMs,omitempty"`
	// The vSwitch ID. This parameter is optional for agent_app.
	//
	// example:
	//
	// vsw-bp1s5fnvk4gn2tws0****
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The VPC ID. This parameter is optional for agent_app.
	//
	// example:
	//
	// vpc-bp1qpo0x2n5g0a4tz****
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s ConnectorProperties) String() string {
	return dara.Prettify(s)
}

func (s ConnectorProperties) GoString() string {
	return s.String()
}

func (s *ConnectorProperties) GetChannelType() *string {
	return s.ChannelType
}

func (s *ConnectorProperties) GetDryRunRequestBody() *string {
	return s.DryRunRequestBody
}

func (s *ConnectorProperties) GetMaxRetries() *string {
	return s.MaxRetries
}

func (s *ConnectorProperties) GetModelList() *string {
	return s.ModelList
}

func (s *ConnectorProperties) GetNetwork() *string {
	return s.Network
}

func (s *ConnectorProperties) GetProtocol() *string {
	return s.Protocol
}

func (s *ConnectorProperties) GetQpsLimit() *string {
	return s.QpsLimit
}

func (s *ConnectorProperties) GetRegion() *string {
	return s.Region
}

func (s *ConnectorProperties) GetResponseBodyPath() *string {
	return s.ResponseBodyPath
}

func (s *ConnectorProperties) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *ConnectorProperties) GetTimeoutMs() *string {
	return s.TimeoutMs
}

func (s *ConnectorProperties) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *ConnectorProperties) GetVpcId() *string {
	return s.VpcId
}

func (s *ConnectorProperties) SetChannelType(v string) *ConnectorProperties {
	s.ChannelType = &v
	return s
}

func (s *ConnectorProperties) SetDryRunRequestBody(v string) *ConnectorProperties {
	s.DryRunRequestBody = &v
	return s
}

func (s *ConnectorProperties) SetMaxRetries(v string) *ConnectorProperties {
	s.MaxRetries = &v
	return s
}

func (s *ConnectorProperties) SetModelList(v string) *ConnectorProperties {
	s.ModelList = &v
	return s
}

func (s *ConnectorProperties) SetNetwork(v string) *ConnectorProperties {
	s.Network = &v
	return s
}

func (s *ConnectorProperties) SetProtocol(v string) *ConnectorProperties {
	s.Protocol = &v
	return s
}

func (s *ConnectorProperties) SetQpsLimit(v string) *ConnectorProperties {
	s.QpsLimit = &v
	return s
}

func (s *ConnectorProperties) SetRegion(v string) *ConnectorProperties {
	s.Region = &v
	return s
}

func (s *ConnectorProperties) SetResponseBodyPath(v string) *ConnectorProperties {
	s.ResponseBodyPath = &v
	return s
}

func (s *ConnectorProperties) SetSecurityGroupId(v string) *ConnectorProperties {
	s.SecurityGroupId = &v
	return s
}

func (s *ConnectorProperties) SetTimeoutMs(v string) *ConnectorProperties {
	s.TimeoutMs = &v
	return s
}

func (s *ConnectorProperties) SetVSwitchId(v string) *ConnectorProperties {
	s.VSwitchId = &v
	return s
}

func (s *ConnectorProperties) SetVpcId(v string) *ConnectorProperties {
	s.VpcId = &v
	return s
}

func (s *ConnectorProperties) Validate() error {
	return dara.Validate(s)
}
