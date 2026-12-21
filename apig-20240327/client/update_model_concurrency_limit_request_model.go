// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateModelConcurrencyLimitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConsumerGroups(v []*UpdateModelConcurrencyLimitRequestConsumerGroups) *UpdateModelConcurrencyLimitRequest
	GetConsumerGroups() []*UpdateModelConcurrencyLimitRequestConsumerGroups
	SetConsumers(v []*UpdateModelConcurrencyLimitRequestConsumers) *UpdateModelConcurrencyLimitRequest
	GetConsumers() []*UpdateModelConcurrencyLimitRequestConsumers
	SetExpectedRevision(v int64) *UpdateModelConcurrencyLimitRequest
	GetExpectedRevision() *int64
	SetGlobalConcurrency(v int64) *UpdateModelConcurrencyLimitRequest
	GetGlobalConcurrency() *int64
}

type UpdateModelConcurrencyLimitRequest struct {
	// The list of per-member limits for consumer groups. Members of the same group are counted independently. If this parameter is omitted or an empty array is passed, all concurrency rules for the model are cleared.
	//
	// example:
	//
	// [{"consumerGroupId":"csg-example01","concurrency":300}]
	ConsumerGroups []*UpdateModelConcurrencyLimitRequestConsumerGroups `json:"consumerGroups,omitempty" xml:"consumerGroups,omitempty" type:"Repeated"`
	// The complete list of consumer limits. Pass an empty array to clear the consumer limits for the model.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"consumerId":"cs-example01","concurrency":300}]
	Consumers []*UpdateModelConcurrencyLimitRequestConsumers `json:"consumers,omitempty" xml:"consumers,omitempty" type:"Repeated"`
	// The revision returned by the last query. Set this parameter to 0 for the first configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	ExpectedRevision *int64 `json:"expectedRevision,omitempty" xml:"expectedRevision,omitempty"`
	// The maximum total number of concurrent requests for the model within the instance. If this parameter is omitted, the global limit is disabled.
	//
	// example:
	//
	// 1800
	GlobalConcurrency *int64 `json:"globalConcurrency,omitempty" xml:"globalConcurrency,omitempty"`
}

func (s UpdateModelConcurrencyLimitRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConcurrencyLimitRequest) GoString() string {
	return s.String()
}

func (s *UpdateModelConcurrencyLimitRequest) GetConsumerGroups() []*UpdateModelConcurrencyLimitRequestConsumerGroups {
	return s.ConsumerGroups
}

func (s *UpdateModelConcurrencyLimitRequest) GetConsumers() []*UpdateModelConcurrencyLimitRequestConsumers {
	return s.Consumers
}

func (s *UpdateModelConcurrencyLimitRequest) GetExpectedRevision() *int64 {
	return s.ExpectedRevision
}

func (s *UpdateModelConcurrencyLimitRequest) GetGlobalConcurrency() *int64 {
	return s.GlobalConcurrency
}

func (s *UpdateModelConcurrencyLimitRequest) SetConsumerGroups(v []*UpdateModelConcurrencyLimitRequestConsumerGroups) *UpdateModelConcurrencyLimitRequest {
	s.ConsumerGroups = v
	return s
}

func (s *UpdateModelConcurrencyLimitRequest) SetConsumers(v []*UpdateModelConcurrencyLimitRequestConsumers) *UpdateModelConcurrencyLimitRequest {
	s.Consumers = v
	return s
}

func (s *UpdateModelConcurrencyLimitRequest) SetExpectedRevision(v int64) *UpdateModelConcurrencyLimitRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *UpdateModelConcurrencyLimitRequest) SetGlobalConcurrency(v int64) *UpdateModelConcurrencyLimitRequest {
	s.GlobalConcurrency = &v
	return s
}

func (s *UpdateModelConcurrencyLimitRequest) Validate() error {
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

type UpdateModelConcurrencyLimitRequestConsumerGroups struct {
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

func (s UpdateModelConcurrencyLimitRequestConsumerGroups) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConcurrencyLimitRequestConsumerGroups) GoString() string {
	return s.String()
}

func (s *UpdateModelConcurrencyLimitRequestConsumerGroups) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *UpdateModelConcurrencyLimitRequestConsumerGroups) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *UpdateModelConcurrencyLimitRequestConsumerGroups) SetConcurrency(v int64) *UpdateModelConcurrencyLimitRequestConsumerGroups {
	s.Concurrency = &v
	return s
}

func (s *UpdateModelConcurrencyLimitRequestConsumerGroups) SetConsumerGroupId(v string) *UpdateModelConcurrencyLimitRequestConsumerGroups {
	s.ConsumerGroupId = &v
	return s
}

func (s *UpdateModelConcurrencyLimitRequestConsumerGroups) Validate() error {
	return dara.Validate(s)
}

type UpdateModelConcurrencyLimitRequestConsumers struct {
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

func (s UpdateModelConcurrencyLimitRequestConsumers) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConcurrencyLimitRequestConsumers) GoString() string {
	return s.String()
}

func (s *UpdateModelConcurrencyLimitRequestConsumers) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *UpdateModelConcurrencyLimitRequestConsumers) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *UpdateModelConcurrencyLimitRequestConsumers) SetConcurrency(v int64) *UpdateModelConcurrencyLimitRequestConsumers {
	s.Concurrency = &v
	return s
}

func (s *UpdateModelConcurrencyLimitRequestConsumers) SetConsumerId(v string) *UpdateModelConcurrencyLimitRequestConsumers {
	s.ConsumerId = &v
	return s
}

func (s *UpdateModelConcurrencyLimitRequestConsumers) Validate() error {
	return dara.Validate(s)
}
