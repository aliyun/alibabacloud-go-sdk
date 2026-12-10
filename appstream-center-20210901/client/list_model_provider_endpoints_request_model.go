// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelProviderEndpointsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentPlatform(v string) *ListModelProviderEndpointsRequest
	GetAgentPlatform() *string
	SetAgentProvider(v string) *ListModelProviderEndpointsRequest
	GetAgentProvider() *string
	SetBizType(v int32) *ListModelProviderEndpointsRequest
	GetBizType() *int32
	SetLanguage(v string) *ListModelProviderEndpointsRequest
	GetLanguage() *string
	SetProviderName(v string) *ListModelProviderEndpointsRequest
	GetProviderName() *string
}

type ListModelProviderEndpointsRequest struct {
	// The name of the agent platform. This parameter is not processed and is passed through only for redundancy, such as ENTERPRISE.
	//
	// example:
	//
	// ENTERPRISE_AGENTIC_COMPUTER
	AgentPlatform *string `json:"AgentPlatform,omitempty" xml:"AgentPlatform,omitempty"`
	// The name of the agent provider, such as HermesAgent or OpenClaw. If specified, the providerName of the returned endpoint is the alias from the perspective of the specified agent provider.
	//
	// example:
	//
	// AgenticComputer
	AgentProvider *string `json:"AgentProvider,omitempty" xml:"AgentProvider,omitempty"`
	// The business type.
	//
	// example:
	//
	// 1
	BizType *int32 `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The display language for provider and endpoint descriptions. Valid values: zh-CN, en-US, ja-JP, and zh-TW. Default value: zh-CN.
	//
	// example:
	//
	// zh-CN
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The name of the model provider, such as bailian, moonshot, or siliconflow. If you do not specify this parameter, the endpoint configurations of all managed providers are returned.
	//
	// example:
	//
	// bailian
	ProviderName *string `json:"ProviderName,omitempty" xml:"ProviderName,omitempty"`
}

func (s ListModelProviderEndpointsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListModelProviderEndpointsRequest) GoString() string {
	return s.String()
}

func (s *ListModelProviderEndpointsRequest) GetAgentPlatform() *string {
	return s.AgentPlatform
}

func (s *ListModelProviderEndpointsRequest) GetAgentProvider() *string {
	return s.AgentProvider
}

func (s *ListModelProviderEndpointsRequest) GetBizType() *int32 {
	return s.BizType
}

func (s *ListModelProviderEndpointsRequest) GetLanguage() *string {
	return s.Language
}

func (s *ListModelProviderEndpointsRequest) GetProviderName() *string {
	return s.ProviderName
}

func (s *ListModelProviderEndpointsRequest) SetAgentPlatform(v string) *ListModelProviderEndpointsRequest {
	s.AgentPlatform = &v
	return s
}

func (s *ListModelProviderEndpointsRequest) SetAgentProvider(v string) *ListModelProviderEndpointsRequest {
	s.AgentProvider = &v
	return s
}

func (s *ListModelProviderEndpointsRequest) SetBizType(v int32) *ListModelProviderEndpointsRequest {
	s.BizType = &v
	return s
}

func (s *ListModelProviderEndpointsRequest) SetLanguage(v string) *ListModelProviderEndpointsRequest {
	s.Language = &v
	return s
}

func (s *ListModelProviderEndpointsRequest) SetProviderName(v string) *ListModelProviderEndpointsRequest {
	s.ProviderName = &v
	return s
}

func (s *ListModelProviderEndpointsRequest) Validate() error {
	return dara.Validate(s)
}
