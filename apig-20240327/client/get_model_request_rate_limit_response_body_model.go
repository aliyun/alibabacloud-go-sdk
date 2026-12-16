// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelRequestRateLimitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetModelRequestRateLimitResponseBody
	GetCode() *string
	SetData(v *GetModelRequestRateLimitResponseBodyData) *GetModelRequestRateLimitResponseBody
	GetData() *GetModelRequestRateLimitResponseBodyData
	SetMessage(v string) *GetModelRequestRateLimitResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetModelRequestRateLimitResponseBody
	GetRequestId() *string
}

type GetModelRequestRateLimitResponseBody struct {
	// The result code of the request. The value is Ok if the request is successful.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The saved limits, revision, and rule IDs of the current model.
	//
	// example:
	//
	// {"gatewayId":"gw-example01","modelId":"msc-example01","revision":1,"appliedRevision":1,"globalRpm":1800,"consumers":[{"consumerId":"cs-example01","rpm":300}],"globalRuleId":"model-rpm/gw-example01/msc-example01/global","consumerRuleIds":{"cs-example01":"model-rpm/gw-example01/msc-example01/consumer/cs-example01"}}
	Data *GetModelRequestRateLimitResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error message. This field is omitted if the request is successful.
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

func (s GetModelRequestRateLimitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetModelRequestRateLimitResponseBody) GoString() string {
	return s.String()
}

func (s *GetModelRequestRateLimitResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetModelRequestRateLimitResponseBody) GetData() *GetModelRequestRateLimitResponseBodyData {
	return s.Data
}

func (s *GetModelRequestRateLimitResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetModelRequestRateLimitResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetModelRequestRateLimitResponseBody) SetCode(v string) *GetModelRequestRateLimitResponseBody {
	s.Code = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBody) SetData(v *GetModelRequestRateLimitResponseBodyData) *GetModelRequestRateLimitResponseBody {
	s.Data = v
	return s
}

func (s *GetModelRequestRateLimitResponseBody) SetMessage(v string) *GetModelRequestRateLimitResponseBody {
	s.Message = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBody) SetRequestId(v string) *GetModelRequestRateLimitResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelRequestRateLimitResponseBodyData struct {
	// The configuration revision that was most recently applied to the control plane.
	//
	// example:
	//
	// 1
	AppliedRevision *int64 `json:"appliedRevision,omitempty" xml:"appliedRevision,omitempty"`
	// The mapping from consumer group IDs to model throttling rule IDs.
	//
	// example:
	//
	// {"csg-example01":"model-rpm/gw-example01/msc-example01/consumer-group/csg-example01"}
	ConsumerGroupRuleIds map[string]*string `json:"consumerGroupRuleIds,omitempty" xml:"consumerGroupRuleIds,omitempty"`
	// The list of per-member limits for consumer groups. Members in the same group are counted independently.
	//
	// example:
	//
	// [{"consumerGroupId":"csg-example01","rpm":300}]
	ConsumerGroups []*GetModelRequestRateLimitResponseBodyDataConsumerGroups `json:"consumerGroups,omitempty" xml:"consumerGroups,omitempty" type:"Repeated"`
	// The mapping from consumer IDs to model throttling rule IDs.
	//
	// example:
	//
	// {"cs-example01":"model-rpm/gw-example01/msc-example01/consumer/cs-example01"}
	ConsumerRuleIds map[string]*string `json:"consumerRuleIds,omitempty" xml:"consumerRuleIds,omitempty"`
	// The list of configured consumer limits for this model.
	//
	// example:
	//
	// [{"consumerId":"cs-example01","rpm":300}]
	Consumers []*GetModelRequestRateLimitResponseBodyDataConsumers `json:"consumers,omitempty" xml:"consumers,omitempty" type:"Repeated"`
	// The instance ID of the dedicated AI gateway.
	//
	// example:
	//
	// gw-example01
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The global requests per minute (RPM) limit shared by all consumers for this model within the instance.
	//
	// example:
	//
	// 1800
	GlobalRpm *int64 `json:"globalRpm,omitempty" xml:"globalRpm,omitempty"`
	// The rule ID for the global limit of the model, which can be matched with the rule hits in the gateway throttling logs. This field is returned only when the global limit is configured.
	//
	// example:
	//
	// model-rpm/gw-example01/msc-example01/global
	GlobalRuleId *string `json:"globalRuleId,omitempty" xml:"globalRuleId,omitempty"`
	// The actual model card ID (starting with mc- or msc-) or the logical model ID (starting with vm-).
	//
	// example:
	//
	// msc-example01
	ModelId *string `json:"modelId,omitempty" xml:"modelId,omitempty"`
	// The saved revision shared by the tokens per minute (TPM) and requests per minute (RPM) configurations of the model. Pass this value as expectedRevision in subsequent modifications.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
}

func (s GetModelRequestRateLimitResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetModelRequestRateLimitResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetModelRequestRateLimitResponseBodyData) GetAppliedRevision() *int64 {
	return s.AppliedRevision
}

func (s *GetModelRequestRateLimitResponseBodyData) GetConsumerGroupRuleIds() map[string]*string {
	return s.ConsumerGroupRuleIds
}

func (s *GetModelRequestRateLimitResponseBodyData) GetConsumerGroups() []*GetModelRequestRateLimitResponseBodyDataConsumerGroups {
	return s.ConsumerGroups
}

func (s *GetModelRequestRateLimitResponseBodyData) GetConsumerRuleIds() map[string]*string {
	return s.ConsumerRuleIds
}

func (s *GetModelRequestRateLimitResponseBodyData) GetConsumers() []*GetModelRequestRateLimitResponseBodyDataConsumers {
	return s.Consumers
}

func (s *GetModelRequestRateLimitResponseBodyData) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetModelRequestRateLimitResponseBodyData) GetGlobalRpm() *int64 {
	return s.GlobalRpm
}

func (s *GetModelRequestRateLimitResponseBodyData) GetGlobalRuleId() *string {
	return s.GlobalRuleId
}

func (s *GetModelRequestRateLimitResponseBodyData) GetModelId() *string {
	return s.ModelId
}

func (s *GetModelRequestRateLimitResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *GetModelRequestRateLimitResponseBodyData) SetAppliedRevision(v int64) *GetModelRequestRateLimitResponseBodyData {
	s.AppliedRevision = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetConsumerGroupRuleIds(v map[string]*string) *GetModelRequestRateLimitResponseBodyData {
	s.ConsumerGroupRuleIds = v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetConsumerGroups(v []*GetModelRequestRateLimitResponseBodyDataConsumerGroups) *GetModelRequestRateLimitResponseBodyData {
	s.ConsumerGroups = v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetConsumerRuleIds(v map[string]*string) *GetModelRequestRateLimitResponseBodyData {
	s.ConsumerRuleIds = v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetConsumers(v []*GetModelRequestRateLimitResponseBodyDataConsumers) *GetModelRequestRateLimitResponseBodyData {
	s.Consumers = v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetGatewayId(v string) *GetModelRequestRateLimitResponseBodyData {
	s.GatewayId = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetGlobalRpm(v int64) *GetModelRequestRateLimitResponseBodyData {
	s.GlobalRpm = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetGlobalRuleId(v string) *GetModelRequestRateLimitResponseBodyData {
	s.GlobalRuleId = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetModelId(v string) *GetModelRequestRateLimitResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) SetRevision(v int64) *GetModelRequestRateLimitResponseBodyData {
	s.Revision = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyData) Validate() error {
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

type GetModelRequestRateLimitResponseBodyDataConsumerGroups struct {
	// The ID of the consumer group.
	//
	// example:
	//
	// csg-example01
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
	// The requests per minute (RPM) limit for each member of the group when using this model.
	//
	// example:
	//
	// 300
	Rpm *int64 `json:"rpm,omitempty" xml:"rpm,omitempty"`
}

func (s GetModelRequestRateLimitResponseBodyDataConsumerGroups) String() string {
	return dara.Prettify(s)
}

func (s GetModelRequestRateLimitResponseBodyDataConsumerGroups) GoString() string {
	return s.String()
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumerGroups) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumerGroups) GetRpm() *int64 {
	return s.Rpm
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumerGroups) SetConsumerGroupId(v string) *GetModelRequestRateLimitResponseBodyDataConsumerGroups {
	s.ConsumerGroupId = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumerGroups) SetRpm(v int64) *GetModelRequestRateLimitResponseBodyDataConsumerGroups {
	s.Rpm = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumerGroups) Validate() error {
	return dara.Validate(s)
}

type GetModelRequestRateLimitResponseBodyDataConsumers struct {
	// The ID of the consumer.
	//
	// example:
	//
	// cs-example01
	ConsumerId *string `json:"consumerId,omitempty" xml:"consumerId,omitempty"`
	// The requests per minute (RPM) limit for the consumer when using this model.
	//
	// example:
	//
	// 300
	Rpm *int64 `json:"rpm,omitempty" xml:"rpm,omitempty"`
}

func (s GetModelRequestRateLimitResponseBodyDataConsumers) String() string {
	return dara.Prettify(s)
}

func (s GetModelRequestRateLimitResponseBodyDataConsumers) GoString() string {
	return s.String()
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumers) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumers) GetRpm() *int64 {
	return s.Rpm
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumers) SetConsumerId(v string) *GetModelRequestRateLimitResponseBodyDataConsumers {
	s.ConsumerId = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumers) SetRpm(v int64) *GetModelRequestRateLimitResponseBodyDataConsumers {
	s.Rpm = &v
	return s
}

func (s *GetModelRequestRateLimitResponseBodyDataConsumers) Validate() error {
	return dara.Validate(s)
}
