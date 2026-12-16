// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateModelRequestRateLimitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConsumerGroups(v []*UpdateModelRequestRateLimitRequestConsumerGroups) *UpdateModelRequestRateLimitRequest
	GetConsumerGroups() []*UpdateModelRequestRateLimitRequestConsumerGroups
	SetConsumers(v []*UpdateModelRequestRateLimitRequestConsumers) *UpdateModelRequestRateLimitRequest
	GetConsumers() []*UpdateModelRequestRateLimitRequestConsumers
	SetExpectedRevision(v int64) *UpdateModelRequestRateLimitRequest
	GetExpectedRevision() *int64
	SetGlobalRpm(v int64) *UpdateModelRequestRateLimitRequest
	GetGlobalRpm() *int64
}

type UpdateModelRequestRateLimitRequest struct {
	// The list of per-member quotas for consumer groups. Members in the same group are counted independently. Omitting this parameter or passing an empty array clears all RPM group rules for the model.
	//
	// example:
	//
	// [{"consumerGroupId":"csg-example01","rpm":300}]
	ConsumerGroups []*UpdateModelRequestRateLimitRequestConsumerGroups `json:"consumerGroups,omitempty" xml:"consumerGroups,omitempty" type:"Repeated"`
	// The complete list of consumer quotas. Pass an empty array to clear the consumer quotas for the model.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"consumerId":"cs-example01","rpm":300}]
	Consumers []*UpdateModelRequestRateLimitRequestConsumers `json:"consumers,omitempty" xml:"consumers,omitempty" type:"Repeated"`
	// The revision returned by the last query. Set this parameter to 0 for the initial configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	ExpectedRevision *int64 `json:"expectedRevision,omitempty" xml:"expectedRevision,omitempty"`
	// The global requests per minute (RPM) limit for the model within the instance. Omitting this parameter disables the global quota.
	//
	// example:
	//
	// 1800
	GlobalRpm *int64 `json:"globalRpm,omitempty" xml:"globalRpm,omitempty"`
}

func (s UpdateModelRequestRateLimitRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelRequestRateLimitRequest) GoString() string {
	return s.String()
}

func (s *UpdateModelRequestRateLimitRequest) GetConsumerGroups() []*UpdateModelRequestRateLimitRequestConsumerGroups {
	return s.ConsumerGroups
}

func (s *UpdateModelRequestRateLimitRequest) GetConsumers() []*UpdateModelRequestRateLimitRequestConsumers {
	return s.Consumers
}

func (s *UpdateModelRequestRateLimitRequest) GetExpectedRevision() *int64 {
	return s.ExpectedRevision
}

func (s *UpdateModelRequestRateLimitRequest) GetGlobalRpm() *int64 {
	return s.GlobalRpm
}

func (s *UpdateModelRequestRateLimitRequest) SetConsumerGroups(v []*UpdateModelRequestRateLimitRequestConsumerGroups) *UpdateModelRequestRateLimitRequest {
	s.ConsumerGroups = v
	return s
}

func (s *UpdateModelRequestRateLimitRequest) SetConsumers(v []*UpdateModelRequestRateLimitRequestConsumers) *UpdateModelRequestRateLimitRequest {
	s.Consumers = v
	return s
}

func (s *UpdateModelRequestRateLimitRequest) SetExpectedRevision(v int64) *UpdateModelRequestRateLimitRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *UpdateModelRequestRateLimitRequest) SetGlobalRpm(v int64) *UpdateModelRequestRateLimitRequest {
	s.GlobalRpm = &v
	return s
}

func (s *UpdateModelRequestRateLimitRequest) Validate() error {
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

type UpdateModelRequestRateLimitRequestConsumerGroups struct {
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

func (s UpdateModelRequestRateLimitRequestConsumerGroups) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelRequestRateLimitRequestConsumerGroups) GoString() string {
	return s.String()
}

func (s *UpdateModelRequestRateLimitRequestConsumerGroups) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *UpdateModelRequestRateLimitRequestConsumerGroups) GetRpm() *int64 {
	return s.Rpm
}

func (s *UpdateModelRequestRateLimitRequestConsumerGroups) SetConsumerGroupId(v string) *UpdateModelRequestRateLimitRequestConsumerGroups {
	s.ConsumerGroupId = &v
	return s
}

func (s *UpdateModelRequestRateLimitRequestConsumerGroups) SetRpm(v int64) *UpdateModelRequestRateLimitRequestConsumerGroups {
	s.Rpm = &v
	return s
}

func (s *UpdateModelRequestRateLimitRequestConsumerGroups) Validate() error {
	return dara.Validate(s)
}

type UpdateModelRequestRateLimitRequestConsumers struct {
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

func (s UpdateModelRequestRateLimitRequestConsumers) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelRequestRateLimitRequestConsumers) GoString() string {
	return s.String()
}

func (s *UpdateModelRequestRateLimitRequestConsumers) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *UpdateModelRequestRateLimitRequestConsumers) GetRpm() *int64 {
	return s.Rpm
}

func (s *UpdateModelRequestRateLimitRequestConsumers) SetConsumerId(v string) *UpdateModelRequestRateLimitRequestConsumers {
	s.ConsumerId = &v
	return s
}

func (s *UpdateModelRequestRateLimitRequestConsumers) SetRpm(v int64) *UpdateModelRequestRateLimitRequestConsumers {
	s.Rpm = &v
	return s
}

func (s *UpdateModelRequestRateLimitRequestConsumers) Validate() error {
	return dara.Validate(s)
}
