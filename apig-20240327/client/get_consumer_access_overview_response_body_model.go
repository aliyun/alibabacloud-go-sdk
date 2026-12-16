// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConsumerAccessOverviewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetConsumerAccessOverviewResponseBody
	GetCode() *string
	SetData(v *GetConsumerAccessOverviewResponseBodyData) *GetConsumerAccessOverviewResponseBody
	GetData() *GetConsumerAccessOverviewResponseBodyData
	SetMessage(v string) *GetConsumerAccessOverviewResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetConsumerAccessOverviewResponseBody
	GetRequestId() *string
}

type GetConsumerAccessOverviewResponseBody struct {
	// The response status code. Ok indicates a successful request, and a specific business error code indicates a failed request.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result returned by the consumer operation.
	//
	// example:
	//
	// {"gateway":{"gatewayId":"gw-example01","name":"team-ai-gateway"},"identityDescription":"对话服务使用的消费者","resources":[{"resourceId":"api-example01","name":"team-chat","resourceType":"ModelApi","models":[],"modelGroups":[]}],"quotas":[],"impacts":[{"gateway":{"gatewayId":"gw-example01","name":"team-ai-gateway"},"resources":["team-chat"],"authorizationCounts":{"modelApis":1,"mcpServers":0,"agentApis":0}}],"modelTpmLimits":[{"modelId":"msc-example01","consumerTpm":300,"globalTpm":1800}],"complete":true}
	Data *GetConsumerAccessOverviewResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The response message that describes the request processing result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBody) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetConsumerAccessOverviewResponseBody) GetData() *GetConsumerAccessOverviewResponseBodyData {
	return s.Data
}

func (s *GetConsumerAccessOverviewResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetConsumerAccessOverviewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetConsumerAccessOverviewResponseBody) SetCode(v string) *GetConsumerAccessOverviewResponseBody {
	s.Code = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBody) SetData(v *GetConsumerAccessOverviewResponseBodyData) *GetConsumerAccessOverviewResponseBody {
	s.Data = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBody) SetMessage(v string) *GetConsumerAccessOverviewResponseBody {
	s.Message = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBody) SetRequestId(v string) *GetConsumerAccessOverviewResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetConsumerAccessOverviewResponseBodyData struct {
	// Indicates whether the query result is complete. A successful response returns a complete projection.
	//
	// example:
	//
	// true
	Complete *bool `json:"complete,omitempty" xml:"complete,omitempty"`
	// The identifier and name of the gateway in the current context.
	//
	// example:
	//
	// {"gatewayId":"gw-example01","name":"team-ai-gateway"}
	Gateway *GetConsumerAccessOverviewResponseBodyDataGateway `json:"gateway,omitempty" xml:"gateway,omitempty" type:"Struct"`
	// The description text of the consumer.
	//
	// example:
	//
	// Consumer for business applications
	IdentityDescription *string `json:"identityDescription,omitempty" xml:"identityDescription,omitempty"`
	// The impact of authorization configurations for the consumer in readable gateways within the local region.
	//
	// example:
	//
	// [{"gateway":{"gatewayId":"gw-example01","name":"team-ai-gateway"},"resources":["team-chat"],"authorizationCounts":{"modelApis":1,"mcpServers":0,"agentApis":0}}]
	Impacts []*GetConsumerAccessOverviewResponseBodyDataImpacts `json:"impacts,omitempty" xml:"impacts,omitempty" type:"Repeated"`
	// The list of models in the target dedicated instance that have a configured global limit or current consumer limit. Returned when includeModelRpm is set to true. An empty array is returned if no matching models are found.
	//
	// example:
	//
	// [{"modelId":"msc-example01","consumerRpm":300,"globalRpm":1800}]
	ModelRpmLimits []*GetConsumerAccessOverviewResponseBodyDataModelRpmLimits `json:"modelRpmLimits,omitempty" xml:"modelRpmLimits,omitempty" type:"Repeated"`
	// The list of models with configured global or consumer-specific TPM limits in the target dedicated instance. Returned when includeModelTpm is set to true. An empty array is returned if no matching models exist.
	//
	// example:
	//
	// [{"modelId":"msc-example01","consumerTpm":300,"globalTpm":1800}]
	ModelTpmLimits []*GetConsumerAccessOverviewResponseBodyDataModelTpmLimits `json:"modelTpmLimits,omitempty" xml:"modelTpmLimits,omitempty" type:"Repeated"`
	// The quota rules and usage for the consumer and its associated consumer groups.
	//
	// example:
	//
	// [{"ruleId":"rule-example01","subjectId":"cs-example01","subjectType":"consumer","subjectName":"team-app","name":"daily-tokens","limit":100000,"used":1250,"unit":"Token","periodType":"day","windowAlignment":"calendar"}]
	Quotas []*GetConsumerAccessOverviewResponseBodyDataQuotas `json:"quotas,omitempty" xml:"quotas,omitempty" type:"Repeated"`
	// The collection of resources for which the consumer is authorized.
	//
	// example:
	//
	// [{"resourceId":"api-example01","name":"team-chat","resourceType":"ModelApi","models":[{"modelCardId":"msc-example01","name":"text-chat","modelType":"Model","modelSourceId":"ms-example01","modelSourceName":"team-model-source"}],"modelGroups":[]}]
	Resources []*GetConsumerAccessOverviewResponseBodyDataResources `json:"resources,omitempty" xml:"resources,omitempty" type:"Repeated"`
}

func (s GetConsumerAccessOverviewResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyData) GetComplete() *bool {
	return s.Complete
}

func (s *GetConsumerAccessOverviewResponseBodyData) GetGateway() *GetConsumerAccessOverviewResponseBodyDataGateway {
	return s.Gateway
}

func (s *GetConsumerAccessOverviewResponseBodyData) GetIdentityDescription() *string {
	return s.IdentityDescription
}

func (s *GetConsumerAccessOverviewResponseBodyData) GetImpacts() []*GetConsumerAccessOverviewResponseBodyDataImpacts {
	return s.Impacts
}

func (s *GetConsumerAccessOverviewResponseBodyData) GetModelRpmLimits() []*GetConsumerAccessOverviewResponseBodyDataModelRpmLimits {
	return s.ModelRpmLimits
}

func (s *GetConsumerAccessOverviewResponseBodyData) GetModelTpmLimits() []*GetConsumerAccessOverviewResponseBodyDataModelTpmLimits {
	return s.ModelTpmLimits
}

func (s *GetConsumerAccessOverviewResponseBodyData) GetQuotas() []*GetConsumerAccessOverviewResponseBodyDataQuotas {
	return s.Quotas
}

func (s *GetConsumerAccessOverviewResponseBodyData) GetResources() []*GetConsumerAccessOverviewResponseBodyDataResources {
	return s.Resources
}

func (s *GetConsumerAccessOverviewResponseBodyData) SetComplete(v bool) *GetConsumerAccessOverviewResponseBodyData {
	s.Complete = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyData) SetGateway(v *GetConsumerAccessOverviewResponseBodyDataGateway) *GetConsumerAccessOverviewResponseBodyData {
	s.Gateway = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyData) SetIdentityDescription(v string) *GetConsumerAccessOverviewResponseBodyData {
	s.IdentityDescription = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyData) SetImpacts(v []*GetConsumerAccessOverviewResponseBodyDataImpacts) *GetConsumerAccessOverviewResponseBodyData {
	s.Impacts = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyData) SetModelRpmLimits(v []*GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) *GetConsumerAccessOverviewResponseBodyData {
	s.ModelRpmLimits = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyData) SetModelTpmLimits(v []*GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) *GetConsumerAccessOverviewResponseBodyData {
	s.ModelTpmLimits = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyData) SetQuotas(v []*GetConsumerAccessOverviewResponseBodyDataQuotas) *GetConsumerAccessOverviewResponseBodyData {
	s.Quotas = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyData) SetResources(v []*GetConsumerAccessOverviewResponseBodyDataResources) *GetConsumerAccessOverviewResponseBodyData {
	s.Resources = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyData) Validate() error {
	if s.Gateway != nil {
		if err := s.Gateway.Validate(); err != nil {
			return err
		}
	}
	if s.Impacts != nil {
		for _, item := range s.Impacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ModelRpmLimits != nil {
		for _, item := range s.ModelRpmLimits {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ModelTpmLimits != nil {
		for _, item := range s.ModelTpmLimits {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Quotas != nil {
		for _, item := range s.Quotas {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Resources != nil {
		for _, item := range s.Resources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetConsumerAccessOverviewResponseBodyDataGateway struct {
	// The ID of the AI gateway instance to which the resource belongs.
	//
	// example:
	//
	// gw-d00000000000000000000
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The name of the consumer.
	//
	// example:
	//
	// beta-consumer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataGateway) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataGateway) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataGateway) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetConsumerAccessOverviewResponseBodyDataGateway) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataGateway) SetGatewayId(v string) *GetConsumerAccessOverviewResponseBodyDataGateway {
	s.GatewayId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataGateway) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataGateway {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataGateway) Validate() error {
	return dara.Validate(s)
}

type GetConsumerAccessOverviewResponseBodyDataImpacts struct {
	// The number of authorization configurations grouped by resource type.
	//
	// example:
	//
	// {"modelApis":1,"mcpServers":0,"agentApis":0}
	AuthorizationCounts *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts `json:"authorizationCounts,omitempty" xml:"authorizationCounts,omitempty" type:"Struct"`
	// The identifier and name of the gateway in the current context.
	//
	// example:
	//
	// {"gatewayId":"gw-example01","name":"team-ai-gateway"}
	Gateway *GetConsumerAccessOverviewResponseBodyDataImpactsGateway `json:"gateway,omitempty" xml:"gateway,omitempty" type:"Struct"`
	// The collection of resources for which the consumer is authorized.
	//
	// example:
	//
	// ["team-chat"]
	Resources []*string `json:"resources,omitempty" xml:"resources,omitempty" type:"Repeated"`
}

func (s GetConsumerAccessOverviewResponseBodyDataImpacts) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataImpacts) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpacts) GetAuthorizationCounts() *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts {
	return s.AuthorizationCounts
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpacts) GetGateway() *GetConsumerAccessOverviewResponseBodyDataImpactsGateway {
	return s.Gateway
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpacts) GetResources() []*string {
	return s.Resources
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpacts) SetAuthorizationCounts(v *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) *GetConsumerAccessOverviewResponseBodyDataImpacts {
	s.AuthorizationCounts = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpacts) SetGateway(v *GetConsumerAccessOverviewResponseBodyDataImpactsGateway) *GetConsumerAccessOverviewResponseBodyDataImpacts {
	s.Gateway = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpacts) SetResources(v []*string) *GetConsumerAccessOverviewResponseBodyDataImpacts {
	s.Resources = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpacts) Validate() error {
	if s.AuthorizationCounts != nil {
		if err := s.AuthorizationCounts.Validate(); err != nil {
			return err
		}
	}
	if s.Gateway != nil {
		if err := s.Gateway.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts struct {
	// The number of agent APIs with configured authorizations.
	//
	// example:
	//
	// 1
	AgentApis *int32 `json:"agentApis,omitempty" xml:"agentApis,omitempty"`
	// The number of MCP servers with configured authorizations.
	//
	// example:
	//
	// 1
	McpServers *int32 `json:"mcpServers,omitempty" xml:"mcpServers,omitempty"`
	// The number of model APIs with configured authorizations.
	//
	// example:
	//
	// 1
	ModelApis *int32 `json:"modelApis,omitempty" xml:"modelApis,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) GetAgentApis() *int32 {
	return s.AgentApis
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) GetMcpServers() *int32 {
	return s.McpServers
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) GetModelApis() *int32 {
	return s.ModelApis
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) SetAgentApis(v int32) *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts {
	s.AgentApis = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) SetMcpServers(v int32) *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts {
	s.McpServers = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) SetModelApis(v int32) *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts {
	s.ModelApis = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsAuthorizationCounts) Validate() error {
	return dara.Validate(s)
}

type GetConsumerAccessOverviewResponseBodyDataImpactsGateway struct {
	// The ID of the AI gateway instance to which the resource belongs.
	//
	// example:
	//
	// gw-d00000000000000000000
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The name of the consumer.
	//
	// example:
	//
	// beta-consumer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataImpactsGateway) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataImpactsGateway) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsGateway) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsGateway) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsGateway) SetGatewayId(v string) *GetConsumerAccessOverviewResponseBodyDataImpactsGateway {
	s.GatewayId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsGateway) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataImpactsGateway {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataImpactsGateway) Validate() error {
	return dara.Validate(s)
}

type GetConsumerAccessOverviewResponseBodyDataModelRpmLimits struct {
	// The groups to which the consumer currently belongs and that have configured limits for the model.
	//
	// example:
	//
	// [{"consumerGroupId":"csg-example01","name":"team-apps","rpm":300}]
	ConsumerGroups []*GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups `json:"consumerGroups,omitempty" xml:"consumerGroups,omitempty" type:"Repeated"`
	// The maximum requests per minute for the current consumer using this model. This field is returned only when a rule is configured for this consumer.
	//
	// example:
	//
	// 300
	ConsumerRpm *int64 `json:"consumerRpm,omitempty" xml:"consumerRpm,omitempty"`
	// The lowest requests per minute limit among individual and effective group rules. The global model limit applies separately.
	//
	// example:
	//
	// 300
	EffectiveRpm *int64 `json:"effectiveRpm,omitempty" xml:"effectiveRpm,omitempty"`
	// The maximum requests per minute shared by all consumers for this model within the instance. This field is returned only when a global model limit is configured.
	//
	// example:
	//
	// 1800
	GlobalRpm *int64 `json:"globalRpm,omitempty" xml:"globalRpm,omitempty"`
	// The actual model card ID (starting with mc- or msc-) or the logical model ID (starting with vm-).
	//
	// example:
	//
	// msc-example01
	ModelId *string `json:"modelId,omitempty" xml:"modelId,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) GetConsumerGroups() []*GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups {
	return s.ConsumerGroups
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) GetConsumerRpm() *int64 {
	return s.ConsumerRpm
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) GetEffectiveRpm() *int64 {
	return s.EffectiveRpm
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) GetGlobalRpm() *int64 {
	return s.GlobalRpm
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) GetModelId() *string {
	return s.ModelId
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) SetConsumerGroups(v []*GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits {
	s.ConsumerGroups = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) SetConsumerRpm(v int64) *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits {
	s.ConsumerRpm = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) SetEffectiveRpm(v int64) *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits {
	s.EffectiveRpm = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) SetGlobalRpm(v int64) *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits {
	s.GlobalRpm = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) SetModelId(v string) *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits {
	s.ModelId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimits) Validate() error {
	if s.ConsumerGroups != nil {
		for _, item := range s.ConsumerGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups struct {
	// The stable consumer group ID corresponding to the inherited rule.
	//
	// example:
	//
	// csg-example01
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
	// The current name of the consumer group.
	//
	// example:
	//
	// team-apps
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The maximum requests per minute for each member of the group on this model.
	//
	// example:
	//
	// 300
	Rpm *int64 `json:"rpm,omitempty" xml:"rpm,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) GetRpm() *int64 {
	return s.Rpm
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) SetConsumerGroupId(v string) *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups {
	s.ConsumerGroupId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) SetRpm(v int64) *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups {
	s.Rpm = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelRpmLimitsConsumerGroups) Validate() error {
	return dara.Validate(s)
}

type GetConsumerAccessOverviewResponseBodyDataModelTpmLimits struct {
	// The groups to which the consumer currently belongs and that have configured limits for the model.
	//
	// example:
	//
	// [{"consumerGroupId":"csg-example01","name":"team-apps","tpm":300}]
	ConsumerGroups []*GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups `json:"consumerGroups,omitempty" xml:"consumerGroups,omitempty" type:"Repeated"`
	// The maximum number of tokens per minute that the current consumer can use for the model. Returned only when a rule is configured for the consumer.
	//
	// example:
	//
	// 300
	ConsumerTpm *int64 `json:"consumerTpm,omitempty" xml:"consumerTpm,omitempty"`
	// The lowest tokens per minute limit among individual and effective group rules. The global model limit applies separately.
	//
	// example:
	//
	// 300
	EffectiveTpm *int64 `json:"effectiveTpm,omitempty" xml:"effectiveTpm,omitempty"`
	// The maximum number of tokens per minute shared by all consumers for the model within the instance. Returned only when a global limit is configured for the model.
	//
	// example:
	//
	// 1800
	GlobalTpm *int64 `json:"globalTpm,omitempty" xml:"globalTpm,omitempty"`
	// The physical model card ID starting with msc- or the logical model ID starting with vm-.
	//
	// example:
	//
	// msc-example01
	ModelId *string `json:"modelId,omitempty" xml:"modelId,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) GetConsumerGroups() []*GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups {
	return s.ConsumerGroups
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) GetConsumerTpm() *int64 {
	return s.ConsumerTpm
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) GetEffectiveTpm() *int64 {
	return s.EffectiveTpm
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) GetGlobalTpm() *int64 {
	return s.GlobalTpm
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) GetModelId() *string {
	return s.ModelId
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) SetConsumerGroups(v []*GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits {
	s.ConsumerGroups = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) SetConsumerTpm(v int64) *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits {
	s.ConsumerTpm = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) SetEffectiveTpm(v int64) *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits {
	s.EffectiveTpm = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) SetGlobalTpm(v int64) *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits {
	s.GlobalTpm = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) SetModelId(v string) *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits {
	s.ModelId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimits) Validate() error {
	if s.ConsumerGroups != nil {
		for _, item := range s.ConsumerGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups struct {
	// The stable consumer group ID corresponding to the inherited rule.
	//
	// example:
	//
	// csg-example01
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
	// The current name of the consumer group.
	//
	// example:
	//
	// team-apps
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The maximum number of tokens per minute for each member of the group on this model.
	//
	// example:
	//
	// 300
	Tpm *int64 `json:"tpm,omitempty" xml:"tpm,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) GetTpm() *int64 {
	return s.Tpm
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) SetConsumerGroupId(v string) *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups {
	s.ConsumerGroupId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) SetTpm(v int64) *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups {
	s.Tpm = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataModelTpmLimitsConsumerGroups) Validate() error {
	return dara.Validate(s)
}

type GetConsumerAccessOverviewResponseBodyDataQuotas struct {
	// The quota limit for the current rule. The unit of measurement is the same as the unit field.
	//
	// example:
	//
	// 1000000
	Limit *int64 `json:"limit,omitempty" xml:"limit,omitempty"`
	// The name of the consumer.
	//
	// example:
	//
	// beta-consumer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The multiplier for the custom period.
	//
	// example:
	//
	// 1
	PeriodMultiplier *int64 `json:"periodMultiplier,omitempty" xml:"periodMultiplier,omitempty"`
	// The type of the quota period. Valid values: day, week, and month.
	//
	// example:
	//
	// day
	PeriodType *string `json:"periodType,omitempty" xml:"periodType,omitempty"`
	// The ID of the quota rule.
	//
	// example:
	//
	// qr-d00000000000000000000
	RuleId *string `json:"ruleId,omitempty" xml:"ruleId,omitempty"`
	// The ID of the subject to which the quota belongs.
	//
	// example:
	//
	// cs-d00000000000000000000
	SubjectId *string `json:"subjectId,omitempty" xml:"subjectId,omitempty"`
	// The name of the subject to which the quota belongs.
	//
	// example:
	//
	// beta-consumer
	SubjectName *string `json:"subjectName,omitempty" xml:"subjectName,omitempty"`
	// The type of the quota subject. Valid values: consumer and consumer_group.
	//
	// example:
	//
	// consumer
	SubjectType *string `json:"subjectType,omitempty" xml:"subjectType,omitempty"`
	// The unit of measurement for the quota.
	//
	// example:
	//
	// token
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
	// The used quota within the current period for the rule. The unit of measurement is the same as the unit field.
	//
	// example:
	//
	// 100
	Used *float64 `json:"used,omitempty" xml:"used,omitempty"`
	// The alignment method for the period window. Valid values: calendar for natural periods and epoch for custom base periods.
	//
	// example:
	//
	// calendar
	WindowAlignment *string `json:"windowAlignment,omitempty" xml:"windowAlignment,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataQuotas) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataQuotas) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetLimit() *int64 {
	return s.Limit
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetPeriodMultiplier() *int64 {
	return s.PeriodMultiplier
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetPeriodType() *string {
	return s.PeriodType
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetRuleId() *string {
	return s.RuleId
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetSubjectId() *string {
	return s.SubjectId
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetSubjectName() *string {
	return s.SubjectName
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetSubjectType() *string {
	return s.SubjectType
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetUnit() *string {
	return s.Unit
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetUsed() *float64 {
	return s.Used
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) GetWindowAlignment() *string {
	return s.WindowAlignment
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetLimit(v int64) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.Limit = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetPeriodMultiplier(v int64) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.PeriodMultiplier = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetPeriodType(v string) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.PeriodType = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetRuleId(v string) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.RuleId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetSubjectId(v string) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.SubjectId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetSubjectName(v string) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.SubjectName = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetSubjectType(v string) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.SubjectType = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetUnit(v string) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.Unit = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetUsed(v float64) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.Used = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) SetWindowAlignment(v string) *GetConsumerAccessOverviewResponseBodyDataQuotas {
	s.WindowAlignment = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataQuotas) Validate() error {
	return dara.Validate(s)
}

type GetConsumerAccessOverviewResponseBodyDataResources struct {
	// Specifies whether the authorization scope of the resource includes all models.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	AllModels *bool `json:"allModels,omitempty" xml:"allModels,omitempty"`
	// Specifies whether the authorization scope of the MCP resource includes all tools.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	AllTools *bool `json:"allTools,omitempty" xml:"allTools,omitempty"`
	// The name of the consumer group that grants this authorization.
	//
	// example:
	//
	// beta-consumer-group
	ConsumerGroupName *string `json:"consumerGroupName,omitempty" xml:"consumerGroupName,omitempty"`
	// The desired and applied states of the model entitlement projection. Omitted when no state row exists.
	//
	// example:
	//
	// {"desiredRevision":2,"appliedRevision":1,"status":"Pending"}
	EntitlementState *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState `json:"entitlementState,omitempty" xml:"entitlementState,omitempty" type:"Struct"`
	// Null for long-term authorizations. Formatted as RFC3339 for short-term authorizations that support lossless projection. Omitted when unknown.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-31T23:59:59Z
	ExpireTime *string `json:"expireTime,omitempty" xml:"expireTime,omitempty"`
	// The accessible model groups and their model collections.
	//
	// example:
	//
	// [{"modelGroupId":"mg-example01","name":"chat-models","models":[{"modelCardId":"msc-example01","name":"text-chat","modelType":"Model","modelSourceId":"ms-example01","modelSourceName":"team-model-source"}]}]
	ModelGroups []*GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups `json:"modelGroups,omitempty" xml:"modelGroups,omitempty" type:"Repeated"`
	// The list of accessible model endpoints within the current resource scope.
	//
	// example:
	//
	// [{"modelCardId":"msc-example01","name":"text-chat","modelType":"Model","modelSourceId":"ms-example01","modelSourceName":"team-model-source"}]
	Models []*GetConsumerAccessOverviewResponseBodyDataResourcesModels `json:"models,omitempty" xml:"models,omitempty" type:"Repeated"`
	// The name of the consumer.
	//
	// example:
	//
	// beta-consumer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The immutable identifier of the authorized resource.
	//
	// example:
	//
	// api-d00000000000000000000
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The resource type. Valid values: ModelApi, MCP, and Agent.
	//
	// example:
	//
	// ModelApi
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// The list of MCP tool names that can be called within the resource scope.
	//
	// example:
	//
	// ["search"]
	Tools []*string `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s GetConsumerAccessOverviewResponseBodyDataResources) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataResources) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetAllModels() *bool {
	return s.AllModels
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetAllTools() *bool {
	return s.AllTools
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetConsumerGroupName() *string {
	return s.ConsumerGroupName
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetEntitlementState() *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState {
	return s.EntitlementState
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetModelGroups() []*GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups {
	return s.ModelGroups
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetModels() []*GetConsumerAccessOverviewResponseBodyDataResourcesModels {
	return s.Models
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetResourceId() *string {
	return s.ResourceId
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) GetTools() []*string {
	return s.Tools
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetAllModels(v bool) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.AllModels = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetAllTools(v bool) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.AllTools = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetConsumerGroupName(v string) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.ConsumerGroupName = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetEntitlementState(v *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.EntitlementState = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetExpireTime(v string) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.ExpireTime = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetModelGroups(v []*GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.ModelGroups = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetModels(v []*GetConsumerAccessOverviewResponseBodyDataResourcesModels) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.Models = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetResourceId(v string) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.ResourceId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetResourceType(v string) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.ResourceType = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) SetTools(v []*string) *GetConsumerAccessOverviewResponseBodyDataResources {
	s.Tools = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResources) Validate() error {
	if s.EntitlementState != nil {
		if err := s.EntitlementState.Validate(); err != nil {
			return err
		}
	}
	if s.ModelGroups != nil {
		for _, item := range s.ModelGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Models != nil {
		for _, item := range s.Models {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState struct {
	// The applied authorization revision number.
	//
	// example:
	//
	// 1
	AppliedRevision *int64 `json:"appliedRevision,omitempty" xml:"appliedRevision,omitempty"`
	// The expected authorization revision number to be delivered.
	//
	// example:
	//
	// 2
	DesiredRevision *int64 `json:"desiredRevision,omitempty" xml:"desiredRevision,omitempty"`
	// The error description when processing fails. Empty when no error occurs.
	//
	// example:
	//
	// Configuration delivery failed
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The entitlement delivery status. Valid values: Pending, Applying, Committed, and Failed.
	//
	// example:
	//
	// Committed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) GetAppliedRevision() *int64 {
	return s.AppliedRevision
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) GetDesiredRevision() *int64 {
	return s.DesiredRevision
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) GetStatus() *string {
	return s.Status
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) SetAppliedRevision(v int64) *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState {
	s.AppliedRevision = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) SetDesiredRevision(v int64) *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState {
	s.DesiredRevision = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) SetErrorMessage(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState {
	s.ErrorMessage = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) SetStatus(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState {
	s.Status = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesEntitlementState) Validate() error {
	return dara.Validate(s)
}

type GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups struct {
	// The name of the consumer group that grants this authorization.
	//
	// example:
	//
	// beta-consumer-group
	ConsumerGroupName *string `json:"consumerGroupName,omitempty" xml:"consumerGroupName,omitempty"`
	// The model group ID, which is the modelGroupId returned by CreateModelGroup.
	//
	// example:
	//
	// mg-d00000000000000000000
	ModelGroupId *string `json:"modelGroupId,omitempty" xml:"modelGroupId,omitempty"`
	// The list of accessible model endpoints within the current resource scope.
	//
	// example:
	//
	// [{"modelCardId":"msc-example01","name":"text-chat","modelType":"Model","modelSourceId":"ms-example01","modelSourceName":"team-model-source"}]
	Models []*GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels `json:"models,omitempty" xml:"models,omitempty" type:"Repeated"`
	// The name of the consumer.
	//
	// example:
	//
	// beta-consumer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) GetConsumerGroupName() *string {
	return s.ConsumerGroupName
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) GetModelGroupId() *string {
	return s.ModelGroupId
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) GetModels() []*GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels {
	return s.Models
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) SetConsumerGroupName(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups {
	s.ConsumerGroupName = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) SetModelGroupId(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups {
	s.ModelGroupId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) SetModels(v []*GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups {
	s.Models = v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroups) Validate() error {
	if s.Models != nil {
		for _, item := range s.Models {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels struct {
	// The name of the consumer group that grants this authorization.
	//
	// example:
	//
	// beta-consumer-group
	ConsumerGroupName *string `json:"consumerGroupName,omitempty" xml:"consumerGroupName,omitempty"`
	// The model identifier. A source model card ID is used for a standard model, and a vm- prefix identifier is used for a logical model endpoint.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
	// The model source ID, which is the modelSourceId returned by CreateAiModelSource.
	//
	// example:
	//
	// ms-d00000000000000000000
	ModelSourceId *string `json:"modelSourceId,omitempty" xml:"modelSourceId,omitempty"`
	// The display name of the model source.
	//
	// example:
	//
	// Model Studio model source
	ModelSourceName *string `json:"modelSourceName,omitempty" xml:"modelSourceName,omitempty"`
	// The model type. Valid values: Model and LogicalModel.
	//
	// example:
	//
	// Model
	ModelType *string `json:"modelType,omitempty" xml:"modelType,omitempty"`
	// The name of the consumer.
	//
	// example:
	//
	// beta-consumer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) GetConsumerGroupName() *string {
	return s.ConsumerGroupName
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) GetModelSourceId() *string {
	return s.ModelSourceId
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) GetModelSourceName() *string {
	return s.ModelSourceName
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) GetModelType() *string {
	return s.ModelType
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) SetConsumerGroupName(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels {
	s.ConsumerGroupName = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) SetModelCardId(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels {
	s.ModelCardId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) SetModelSourceId(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels {
	s.ModelSourceId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) SetModelSourceName(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels {
	s.ModelSourceName = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) SetModelType(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels {
	s.ModelType = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModelGroupsModels) Validate() error {
	return dara.Validate(s)
}

type GetConsumerAccessOverviewResponseBodyDataResourcesModels struct {
	// The name of the consumer group that grants this authorization.
	//
	// example:
	//
	// beta-consumer-group
	ConsumerGroupName *string `json:"consumerGroupName,omitempty" xml:"consumerGroupName,omitempty"`
	// The model identifier. A source model card ID is used for a standard model, and a vm- prefix identifier is used for a logical model endpoint.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
	// The model source ID, which is the modelSourceId returned by CreateAiModelSource.
	//
	// example:
	//
	// ms-d00000000000000000000
	ModelSourceId *string `json:"modelSourceId,omitempty" xml:"modelSourceId,omitempty"`
	// The display name of the model source.
	//
	// example:
	//
	// Model Studio model source
	ModelSourceName *string `json:"modelSourceName,omitempty" xml:"modelSourceName,omitempty"`
	// The model type. Valid values: Model and LogicalModel.
	//
	// example:
	//
	// Model
	ModelType *string `json:"modelType,omitempty" xml:"modelType,omitempty"`
	// The name of the consumer.
	//
	// example:
	//
	// beta-consumer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetConsumerAccessOverviewResponseBodyDataResourcesModels) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerAccessOverviewResponseBodyDataResourcesModels) GoString() string {
	return s.String()
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) GetConsumerGroupName() *string {
	return s.ConsumerGroupName
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) GetModelSourceId() *string {
	return s.ModelSourceId
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) GetModelSourceName() *string {
	return s.ModelSourceName
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) GetModelType() *string {
	return s.ModelType
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) GetName() *string {
	return s.Name
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) SetConsumerGroupName(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModels {
	s.ConsumerGroupName = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) SetModelCardId(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModels {
	s.ModelCardId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) SetModelSourceId(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModels {
	s.ModelSourceId = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) SetModelSourceName(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModels {
	s.ModelSourceName = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) SetModelType(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModels {
	s.ModelType = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) SetName(v string) *GetConsumerAccessOverviewResponseBodyDataResourcesModels {
	s.Name = &v
	return s
}

func (s *GetConsumerAccessOverviewResponseBodyDataResourcesModels) Validate() error {
	return dara.Validate(s)
}
