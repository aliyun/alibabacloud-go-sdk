// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSubscriptionAndNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateSubscriptionAndNotifyStrategyResponseBody
	GetRequestId() *string
	SetSubscriptionAndNotifyStrategy(v *SubscriptionAndNotifyStrategyForModify) *CreateSubscriptionAndNotifyStrategyResponseBody
	GetSubscriptionAndNotifyStrategy() *SubscriptionAndNotifyStrategyForModify
}

type CreateSubscriptionAndNotifyStrategyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 7d0c0a2e-3b41-4f86-9c12-5a67b8d290e3
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The created subscription and notification policy.
	SubscriptionAndNotifyStrategy *SubscriptionAndNotifyStrategyForModify `json:"subscriptionAndNotifyStrategy,omitempty" xml:"subscriptionAndNotifyStrategy,omitempty"`
}

func (s CreateSubscriptionAndNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSubscriptionAndNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSubscriptionAndNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSubscriptionAndNotifyStrategyResponseBody) GetSubscriptionAndNotifyStrategy() *SubscriptionAndNotifyStrategyForModify {
	return s.SubscriptionAndNotifyStrategy
}

func (s *CreateSubscriptionAndNotifyStrategyResponseBody) SetRequestId(v string) *CreateSubscriptionAndNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSubscriptionAndNotifyStrategyResponseBody) SetSubscriptionAndNotifyStrategy(v *SubscriptionAndNotifyStrategyForModify) *CreateSubscriptionAndNotifyStrategyResponseBody {
	s.SubscriptionAndNotifyStrategy = v
	return s
}

func (s *CreateSubscriptionAndNotifyStrategyResponseBody) Validate() error {
	if s.SubscriptionAndNotifyStrategy != nil {
		if err := s.SubscriptionAndNotifyStrategy.Validate(); err != nil {
			return err
		}
	}
	return nil
}
