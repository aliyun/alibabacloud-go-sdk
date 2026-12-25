// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelConcurrencyLimitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetModelConcurrencyLimitResponseBody
	GetCode() *string
	SetData(v *GetModelConcurrencyLimitResponseBodyData) *GetModelConcurrencyLimitResponseBody
	GetData() *GetModelConcurrencyLimitResponseBodyData
	SetMessage(v string) *GetModelConcurrencyLimitResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetModelConcurrencyLimitResponseBody
	GetRequestId() *string
}

type GetModelConcurrencyLimitResponseBody struct {
	// The result code of the request. The value is Ok if the request is successful.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The saved quotas, versions, and rule IDs for the current model.
	//
	// example:
	//
	// {"gatewayId":"gw-example01","modelId":"msc-example01","revision":1,"appliedRevision":1,"globalConcurrency":1800,"consumers":[{"consumerId":"cs-example01","concurrency":300}],"globalRuleId":"model-concurrency/gw-example01/msc-example01/global","consumerRuleIds":{"cs-example01":"model-concurrency/gw-example01/msc-example01/consumer/cs-example01"}}
	Data *GetModelConcurrencyLimitResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The cause of the error. This field can be omitted if the request is successful.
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

func (s GetModelConcurrencyLimitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetModelConcurrencyLimitResponseBody) GoString() string {
	return s.String()
}

func (s *GetModelConcurrencyLimitResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetModelConcurrencyLimitResponseBody) GetData() *GetModelConcurrencyLimitResponseBodyData {
	return s.Data
}

func (s *GetModelConcurrencyLimitResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetModelConcurrencyLimitResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetModelConcurrencyLimitResponseBody) SetCode(v string) *GetModelConcurrencyLimitResponseBody {
	s.Code = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBody) SetData(v *GetModelConcurrencyLimitResponseBodyData) *GetModelConcurrencyLimitResponseBody {
	s.Data = v
	return s
}

func (s *GetModelConcurrencyLimitResponseBody) SetMessage(v string) *GetModelConcurrencyLimitResponseBody {
	s.Message = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBody) SetRequestId(v string) *GetModelConcurrencyLimitResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelConcurrencyLimitResponseBodyData struct {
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
	// The list of per-member quotas for consumer groups. Members of the same group are counted independently.
	//
	// example:
	//
	// [{"consumerGroupId":"csg-example01","concurrency":300}]
	ConsumerGroups []*GetModelConcurrencyLimitResponseBodyDataConsumerGroups `json:"consumerGroups,omitempty" xml:"consumerGroups,omitempty" type:"Repeated"`
	// The mapping from consumer IDs to model throttling rule IDs.
	//
	// example:
	//
	// {"cs-example01":"model-concurrency/gw-example01/msc-example01/consumer/cs-example01"}
	ConsumerRuleIds map[string]*string `json:"consumerRuleIds,omitempty" xml:"consumerRuleIds,omitempty"`
	// The list of configured consumer quotas for this model.
	//
	// example:
	//
	// [{"consumerId":"cs-example01","concurrency":300}]
	Consumers []*GetModelConcurrencyLimitResponseBodyDataConsumers `json:"consumers,omitempty" xml:"consumers,omitempty" type:"Repeated"`
	// The instance ID of the dedicated AI gateway.
	//
	// example:
	//
	// gw-example01
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The maximum number of concurrent requests shared by all consumers for this model within the instance.
	//
	// example:
	//
	// 1800
	GlobalConcurrency *int64 `json:"globalConcurrency,omitempty" xml:"globalConcurrency,omitempty"`
	// The rule ID for the global quota of the model, which can be matched with the rule hits in the gateway throttling logs. This field is returned only when the global quota is configured.
	//
	// example:
	//
	// model-concurrency/gw-example01/msc-example01/global
	GlobalRuleId *string `json:"globalRuleId,omitempty" xml:"globalRuleId,omitempty"`
	// The actual model card ID (starting with mc- or msc-) or the logical model ID (starting with vm-).
	//
	// example:
	//
	// msc-example01
	ModelId *string `json:"modelId,omitempty" xml:"modelId,omitempty"`
	// The saved version shared by the TPM, RPM, and concurrency configurations of the model. Pass this value as expectedRevision for subsequent modifications.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
}

func (s GetModelConcurrencyLimitResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetModelConcurrencyLimitResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetAppliedRevision() *int64 {
	return s.AppliedRevision
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetConsumerGroupRuleIds() map[string]*string {
	return s.ConsumerGroupRuleIds
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetConsumerGroups() []*GetModelConcurrencyLimitResponseBodyDataConsumerGroups {
	return s.ConsumerGroups
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetConsumerRuleIds() map[string]*string {
	return s.ConsumerRuleIds
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetConsumers() []*GetModelConcurrencyLimitResponseBodyDataConsumers {
	return s.Consumers
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetGlobalConcurrency() *int64 {
	return s.GlobalConcurrency
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetGlobalRuleId() *string {
	return s.GlobalRuleId
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetModelId() *string {
	return s.ModelId
}

func (s *GetModelConcurrencyLimitResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetAppliedRevision(v int64) *GetModelConcurrencyLimitResponseBodyData {
	s.AppliedRevision = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetConsumerGroupRuleIds(v map[string]*string) *GetModelConcurrencyLimitResponseBodyData {
	s.ConsumerGroupRuleIds = v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetConsumerGroups(v []*GetModelConcurrencyLimitResponseBodyDataConsumerGroups) *GetModelConcurrencyLimitResponseBodyData {
	s.ConsumerGroups = v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetConsumerRuleIds(v map[string]*string) *GetModelConcurrencyLimitResponseBodyData {
	s.ConsumerRuleIds = v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetConsumers(v []*GetModelConcurrencyLimitResponseBodyDataConsumers) *GetModelConcurrencyLimitResponseBodyData {
	s.Consumers = v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetGatewayId(v string) *GetModelConcurrencyLimitResponseBodyData {
	s.GatewayId = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetGlobalConcurrency(v int64) *GetModelConcurrencyLimitResponseBodyData {
	s.GlobalConcurrency = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetGlobalRuleId(v string) *GetModelConcurrencyLimitResponseBodyData {
	s.GlobalRuleId = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetModelId(v string) *GetModelConcurrencyLimitResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) SetRevision(v int64) *GetModelConcurrencyLimitResponseBodyData {
	s.Revision = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyData) Validate() error {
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

type GetModelConcurrencyLimitResponseBodyDataConsumerGroups struct {
	// The maximum number of concurrent requests for each member of the group using this model.
	//
	// example:
	//
	// 300
	Concurrency *int64 `json:"concurrency,omitempty" xml:"concurrency,omitempty"`
	// The ID of the consumer group.
	//
	// example:
	//
	// csg-example01
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
}

func (s GetModelConcurrencyLimitResponseBodyDataConsumerGroups) String() string {
	return dara.Prettify(s)
}

func (s GetModelConcurrencyLimitResponseBodyDataConsumerGroups) GoString() string {
	return s.String()
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumerGroups) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumerGroups) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumerGroups) SetConcurrency(v int64) *GetModelConcurrencyLimitResponseBodyDataConsumerGroups {
	s.Concurrency = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumerGroups) SetConsumerGroupId(v string) *GetModelConcurrencyLimitResponseBodyDataConsumerGroups {
	s.ConsumerGroupId = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumerGroups) Validate() error {
	return dara.Validate(s)
}

type GetModelConcurrencyLimitResponseBodyDataConsumers struct {
	// The maximum number of concurrent requests for this consumer using this model.
	//
	// example:
	//
	// 300
	Concurrency *int64 `json:"concurrency,omitempty" xml:"concurrency,omitempty"`
	// The ID of the consumer.
	//
	// example:
	//
	// cs-example01
	ConsumerId *string `json:"consumerId,omitempty" xml:"consumerId,omitempty"`
}

func (s GetModelConcurrencyLimitResponseBodyDataConsumers) String() string {
	return dara.Prettify(s)
}

func (s GetModelConcurrencyLimitResponseBodyDataConsumers) GoString() string {
	return s.String()
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumers) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumers) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumers) SetConcurrency(v int64) *GetModelConcurrencyLimitResponseBodyDataConsumers {
	s.Concurrency = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumers) SetConsumerId(v string) *GetModelConcurrencyLimitResponseBodyDataConsumers {
	s.ConsumerId = &v
	return s
}

func (s *GetModelConcurrencyLimitResponseBodyDataConsumers) Validate() error {
	return dara.Validate(s)
}
