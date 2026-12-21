// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateModelConcurrencyLimitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateModelConcurrencyLimitResponseBody
	GetCode() *string
	SetData(v *UpdateModelConcurrencyLimitResponseBodyData) *UpdateModelConcurrencyLimitResponseBody
	GetData() *UpdateModelConcurrencyLimitResponseBodyData
	SetMessage(v string) *UpdateModelConcurrencyLimitResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateModelConcurrencyLimitResponseBody
	GetRequestId() *string
}

type UpdateModelConcurrencyLimitResponseBody struct {
	// The result code of the request. The value is Ok if the request is successful.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The saved limits, version, and rule IDs of the current model.
	//
	// example:
	//
	// {"gatewayId":"gw-example01","modelId":"msc-example01","revision":1,"appliedRevision":1,"globalConcurrency":1800,"consumers":[{"consumerId":"cs-example01","concurrency":300}],"globalRuleId":"model-concurrency/gw-example01/msc-example01/global","consumerRuleIds":{"cs-example01":"model-concurrency/gw-example01/msc-example01/consumer/cs-example01"}}
	Data *UpdateModelConcurrencyLimitResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The cause of the error. This parameter can be omitted if the request is successful.
	//
	// example:
	//
	// The specified gateway does not exist.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 7A35E9B2-4C16-4E90-8A71-24F3BB508C01
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateModelConcurrencyLimitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConcurrencyLimitResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateModelConcurrencyLimitResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateModelConcurrencyLimitResponseBody) GetData() *UpdateModelConcurrencyLimitResponseBodyData {
	return s.Data
}

func (s *UpdateModelConcurrencyLimitResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateModelConcurrencyLimitResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateModelConcurrencyLimitResponseBody) SetCode(v string) *UpdateModelConcurrencyLimitResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBody) SetData(v *UpdateModelConcurrencyLimitResponseBodyData) *UpdateModelConcurrencyLimitResponseBody {
	s.Data = v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBody) SetMessage(v string) *UpdateModelConcurrencyLimitResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBody) SetRequestId(v string) *UpdateModelConcurrencyLimitResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelConcurrencyLimitResponseBodyData struct {
	// The configuration version that was most recently delivered to the control plane successfully.
	//
	// example:
	//
	// 1
	AppliedRevision *int64 `json:"appliedRevision,omitempty" xml:"appliedRevision,omitempty"`
	// The mapping from consumer group IDs to model throttling rule IDs.
	//
	// example:
	//
	// {"csg-example01":"model-concurrency/gw-example01/msc-example01/consumer-group/csg-example01"}
	ConsumerGroupRuleIds map[string]*string `json:"consumerGroupRuleIds,omitempty" xml:"consumerGroupRuleIds,omitempty"`
	// The list of per-member limits for consumer groups. Members of the same group are counted independently.
	//
	// example:
	//
	// [{"consumerGroupId":"csg-example01","concurrency":300}]
	ConsumerGroups []*UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups `json:"consumerGroups,omitempty" xml:"consumerGroups,omitempty" type:"Repeated"`
	// The mapping from consumer IDs to model throttling rule IDs.
	//
	// example:
	//
	// {"cs-example01":"model-concurrency/gw-example01/msc-example01/consumer/cs-example01"}
	ConsumerRuleIds map[string]*string `json:"consumerRuleIds,omitempty" xml:"consumerRuleIds,omitempty"`
	// The list of configured consumer limits for the model.
	//
	// example:
	//
	// [{"consumerId":"cs-example01","concurrency":300}]
	Consumers []*UpdateModelConcurrencyLimitResponseBodyDataConsumers `json:"consumers,omitempty" xml:"consumers,omitempty" type:"Repeated"`
	// The instance ID of the dedicated AI gateway.
	//
	// example:
	//
	// gw-example01
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The maximum number of concurrent requests shared by all consumers for the model within the instance.
	//
	// example:
	//
	// 1800
	GlobalConcurrency *int64 `json:"globalConcurrency,omitempty" xml:"globalConcurrency,omitempty"`
	// The rule ID of the global limit for the model, which can be matched with the rule hits in the gateway throttling logs. This parameter is returned only when the global limit is configured.
	//
	// example:
	//
	// model-concurrency/gw-example01/msc-example01/global
	GlobalRuleId *string `json:"globalRuleId,omitempty" xml:"globalRuleId,omitempty"`
	// The actual model card ID, which starts with mc- or msc-, or the logical model ID, which starts with vm-.
	//
	// example:
	//
	// msc-example01
	ModelId *string `json:"modelId,omitempty" xml:"modelId,omitempty"`
	// The saved version shared by the model TPM, RPM, and concurrency configurations. Pass this value as expectedRevision for subsequent modifications.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
}

func (s UpdateModelConcurrencyLimitResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConcurrencyLimitResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetAppliedRevision() *int64 {
	return s.AppliedRevision
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetConsumerGroupRuleIds() map[string]*string {
	return s.ConsumerGroupRuleIds
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetConsumerGroups() []*UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups {
	return s.ConsumerGroups
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetConsumerRuleIds() map[string]*string {
	return s.ConsumerRuleIds
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetConsumers() []*UpdateModelConcurrencyLimitResponseBodyDataConsumers {
	return s.Consumers
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetGatewayId() *string {
	return s.GatewayId
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetGlobalConcurrency() *int64 {
	return s.GlobalConcurrency
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetGlobalRuleId() *string {
	return s.GlobalRuleId
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetModelId() *string {
	return s.ModelId
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetAppliedRevision(v int64) *UpdateModelConcurrencyLimitResponseBodyData {
	s.AppliedRevision = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetConsumerGroupRuleIds(v map[string]*string) *UpdateModelConcurrencyLimitResponseBodyData {
	s.ConsumerGroupRuleIds = v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetConsumerGroups(v []*UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups) *UpdateModelConcurrencyLimitResponseBodyData {
	s.ConsumerGroups = v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetConsumerRuleIds(v map[string]*string) *UpdateModelConcurrencyLimitResponseBodyData {
	s.ConsumerRuleIds = v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetConsumers(v []*UpdateModelConcurrencyLimitResponseBodyDataConsumers) *UpdateModelConcurrencyLimitResponseBodyData {
	s.Consumers = v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetGatewayId(v string) *UpdateModelConcurrencyLimitResponseBodyData {
	s.GatewayId = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetGlobalConcurrency(v int64) *UpdateModelConcurrencyLimitResponseBodyData {
	s.GlobalConcurrency = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetGlobalRuleId(v string) *UpdateModelConcurrencyLimitResponseBodyData {
	s.GlobalRuleId = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetModelId(v string) *UpdateModelConcurrencyLimitResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) SetRevision(v int64) *UpdateModelConcurrencyLimitResponseBodyData {
	s.Revision = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyData) Validate() error {
	if s.ConsumerGroups != nil {
		for _, item := range s.ConsumerGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Consumers != nil {
		for _, item := range s.Consumers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups struct {
	// The maximum number of concurrent requests for each member of the group using the model. This parameter is required when submitting rules for the group.
	//
	// example:
	//
	// 300
	Concurrency *int64 `json:"concurrency,omitempty" xml:"concurrency,omitempty"`
	// The consumer group ID. This parameter is required when submitting rules for the group.
	//
	// example:
	//
	// csg-example01
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
}

func (s UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups) GoString() string {
	return s.String()
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups) SetConcurrency(v int64) *UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups {
	s.Concurrency = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups) SetConsumerGroupId(v string) *UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups {
	s.ConsumerGroupId = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumerGroups) Validate() error {
	return dara.Validate(s)
}

type UpdateModelConcurrencyLimitResponseBodyDataConsumers struct {
	// The maximum number of concurrent requests for the consumer using the model.
	//
	// This parameter is required.
	//
	// example:
	//
	// 300
	Concurrency *int64 `json:"concurrency,omitempty" xml:"concurrency,omitempty"`
	// The consumer ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cs-example01
	ConsumerId *string `json:"consumerId,omitempty" xml:"consumerId,omitempty"`
}

func (s UpdateModelConcurrencyLimitResponseBodyDataConsumers) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConcurrencyLimitResponseBodyDataConsumers) GoString() string {
	return s.String()
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumers) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumers) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumers) SetConcurrency(v int64) *UpdateModelConcurrencyLimitResponseBodyDataConsumers {
	s.Concurrency = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumers) SetConsumerId(v string) *UpdateModelConcurrencyLimitResponseBodyDataConsumers {
	s.ConsumerId = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponseBodyDataConsumers) Validate() error {
	return dara.Validate(s)
}
