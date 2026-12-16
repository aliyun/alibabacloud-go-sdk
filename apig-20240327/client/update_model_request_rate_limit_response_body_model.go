// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateModelRequestRateLimitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateModelRequestRateLimitResponseBody
	GetCode() *string
	SetData(v *UpdateModelRequestRateLimitResponseBodyData) *UpdateModelRequestRateLimitResponseBody
	GetData() *UpdateModelRequestRateLimitResponseBodyData
	SetMessage(v string) *UpdateModelRequestRateLimitResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateModelRequestRateLimitResponseBody
	GetRequestId() *string
}

type UpdateModelRequestRateLimitResponseBody struct {
	// The result code of the request. The value is Ok if the request is successful.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The saved quotas, version, and rule IDs for the current model.
	//
	// example:
	//
	// {"gatewayId":"gw-example01","modelId":"msc-example01","revision":1,"appliedRevision":1,"globalRpm":1800,"consumers":[{"consumerId":"cs-example01","rpm":300}],"globalRuleId":"model-rpm/gw-example01/msc-example01/global","consumerRuleIds":{"cs-example01":"model-rpm/gw-example01/msc-example01/consumer/cs-example01"}}
	Data *UpdateModelRequestRateLimitResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s UpdateModelRequestRateLimitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelRequestRateLimitResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateModelRequestRateLimitResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateModelRequestRateLimitResponseBody) GetData() *UpdateModelRequestRateLimitResponseBodyData {
	return s.Data
}

func (s *UpdateModelRequestRateLimitResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateModelRequestRateLimitResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateModelRequestRateLimitResponseBody) SetCode(v string) *UpdateModelRequestRateLimitResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBody) SetData(v *UpdateModelRequestRateLimitResponseBodyData) *UpdateModelRequestRateLimitResponseBody {
	s.Data = v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBody) SetMessage(v string) *UpdateModelRequestRateLimitResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBody) SetRequestId(v string) *UpdateModelRequestRateLimitResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelRequestRateLimitResponseBodyData struct {
	// The configuration version that was most recently and successfully delivered to the control plane.
	//
	// example:
	//
	// 1
	AppliedRevision *int64 `json:"appliedRevision,omitempty" xml:"appliedRevision,omitempty"`
	// The mapping of consumer group IDs to model rate limiting rule IDs.
	//
	// example:
	//
	// {"csg-example01":"model-rpm/gw-example01/msc-example01/consumer-group/csg-example01"}
	ConsumerGroupRuleIds map[string]*string `json:"consumerGroupRuleIds,omitempty" xml:"consumerGroupRuleIds,omitempty"`
	// The list of per-member quotas for consumer groups. Members in the same group are counted independently.
	//
	// example:
	//
	// [{"consumerGroupId":"csg-example01","rpm":300}]
	ConsumerGroups []*UpdateModelRequestRateLimitResponseBodyDataConsumerGroups `json:"consumerGroups,omitempty" xml:"consumerGroups,omitempty" type:"Repeated"`
	// The mapping of consumer IDs to model rate limiting rule IDs.
	//
	// example:
	//
	// {"cs-example01":"model-rpm/gw-example01/msc-example01/consumer/cs-example01"}
	ConsumerRuleIds map[string]*string `json:"consumerRuleIds,omitempty" xml:"consumerRuleIds,omitempty"`
	// The list of configured consumer quotas for the model.
	//
	// example:
	//
	// [{"consumerId":"cs-example01","rpm":300}]
	Consumers []*UpdateModelRequestRateLimitResponseBodyDataConsumers `json:"consumers,omitempty" xml:"consumers,omitempty" type:"Repeated"`
	// The instance ID of the dedicated AI gateway.
	//
	// example:
	//
	// gw-example01
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The global requests per minute (RPM) limit for the model shared by all consumers within the instance.
	//
	// example:
	//
	// 1800
	GlobalRpm *int64 `json:"globalRpm,omitempty" xml:"globalRpm,omitempty"`
	// The rule ID for the global model quota. This ID corresponds to the rule hits in the gateway throttling logs. This field is returned only when a global quota is configured.
	//
	// example:
	//
	// model-rpm/gw-example01/msc-example01/global
	GlobalRuleId *string `json:"globalRuleId,omitempty" xml:"globalRuleId,omitempty"`
	// The actual model card ID that starts with mc- or msc-, or the logical model ID that starts with vm-.
	//
	// example:
	//
	// msc-example01
	ModelId *string `json:"modelId,omitempty" xml:"modelId,omitempty"`
	// The saved version shared by the model TPM and RPM configurations. Pass this value as expectedRevision for subsequent modifications.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
}

func (s UpdateModelRequestRateLimitResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelRequestRateLimitResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetAppliedRevision() *int64 {
	return s.AppliedRevision
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetConsumerGroupRuleIds() map[string]*string {
	return s.ConsumerGroupRuleIds
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetConsumerGroups() []*UpdateModelRequestRateLimitResponseBodyDataConsumerGroups {
	return s.ConsumerGroups
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetConsumerRuleIds() map[string]*string {
	return s.ConsumerRuleIds
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetConsumers() []*UpdateModelRequestRateLimitResponseBodyDataConsumers {
	return s.Consumers
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetGatewayId() *string {
	return s.GatewayId
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetGlobalRpm() *int64 {
	return s.GlobalRpm
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetGlobalRuleId() *string {
	return s.GlobalRuleId
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetModelId() *string {
	return s.ModelId
}

func (s *UpdateModelRequestRateLimitResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetAppliedRevision(v int64) *UpdateModelRequestRateLimitResponseBodyData {
	s.AppliedRevision = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetConsumerGroupRuleIds(v map[string]*string) *UpdateModelRequestRateLimitResponseBodyData {
	s.ConsumerGroupRuleIds = v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetConsumerGroups(v []*UpdateModelRequestRateLimitResponseBodyDataConsumerGroups) *UpdateModelRequestRateLimitResponseBodyData {
	s.ConsumerGroups = v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetConsumerRuleIds(v map[string]*string) *UpdateModelRequestRateLimitResponseBodyData {
	s.ConsumerRuleIds = v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetConsumers(v []*UpdateModelRequestRateLimitResponseBodyDataConsumers) *UpdateModelRequestRateLimitResponseBodyData {
	s.Consumers = v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetGatewayId(v string) *UpdateModelRequestRateLimitResponseBodyData {
	s.GatewayId = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetGlobalRpm(v int64) *UpdateModelRequestRateLimitResponseBodyData {
	s.GlobalRpm = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetGlobalRuleId(v string) *UpdateModelRequestRateLimitResponseBodyData {
	s.GlobalRuleId = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetModelId(v string) *UpdateModelRequestRateLimitResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) SetRevision(v int64) *UpdateModelRequestRateLimitResponseBodyData {
	s.Revision = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyData) Validate() error {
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

type UpdateModelRequestRateLimitResponseBodyDataConsumerGroups struct {
	// The consumer group ID. This parameter is required when submitting rules for the group.
	//
	// example:
	//
	// csg-example01
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
	// The requests per minute (RPM) limit for each member of the group using the model. This parameter is required when submitting rules for the group.
	//
	// example:
	//
	// 300
	Rpm *int64 `json:"rpm,omitempty" xml:"rpm,omitempty"`
}

func (s UpdateModelRequestRateLimitResponseBodyDataConsumerGroups) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelRequestRateLimitResponseBodyDataConsumerGroups) GoString() string {
	return s.String()
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumerGroups) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumerGroups) GetRpm() *int64 {
	return s.Rpm
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumerGroups) SetConsumerGroupId(v string) *UpdateModelRequestRateLimitResponseBodyDataConsumerGroups {
	s.ConsumerGroupId = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumerGroups) SetRpm(v int64) *UpdateModelRequestRateLimitResponseBodyDataConsumerGroups {
	s.Rpm = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumerGroups) Validate() error {
	return dara.Validate(s)
}

type UpdateModelRequestRateLimitResponseBodyDataConsumers struct {
	// The consumer ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cs-example01
	ConsumerId *string `json:"consumerId,omitempty" xml:"consumerId,omitempty"`
	// The requests per minute (RPM) limit for the consumer using the model.
	//
	// This parameter is required.
	//
	// example:
	//
	// 300
	Rpm *int64 `json:"rpm,omitempty" xml:"rpm,omitempty"`
}

func (s UpdateModelRequestRateLimitResponseBodyDataConsumers) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelRequestRateLimitResponseBodyDataConsumers) GoString() string {
	return s.String()
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumers) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumers) GetRpm() *int64 {
	return s.Rpm
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumers) SetConsumerId(v string) *UpdateModelRequestRateLimitResponseBodyDataConsumers {
	s.ConsumerId = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumers) SetRpm(v int64) *UpdateModelRequestRateLimitResponseBodyDataConsumers {
	s.Rpm = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponseBodyDataConsumers) Validate() error {
	return dara.Validate(s)
}
