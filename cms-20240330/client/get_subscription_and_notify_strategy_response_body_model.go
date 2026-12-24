// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubscriptionAndNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetSubscriptionAndNotifyStrategyResponseBody
	GetRequestId() *string
	SetSubscriptionAndNotifyStrategy(v *SubscriptionAndNotifyStrategyForView) *GetSubscriptionAndNotifyStrategyResponseBody
	GetSubscriptionAndNotifyStrategy() *SubscriptionAndNotifyStrategyForView
}

type GetSubscriptionAndNotifyStrategyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 1A2B3C4D-5E6F-4A7B-8C9D-0E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The details of the subscription and notification policy, including the basic information of the policy and the associated subscription and notification configurations.
	SubscriptionAndNotifyStrategy *SubscriptionAndNotifyStrategyForView `json:"subscriptionAndNotifyStrategy,omitempty" xml:"subscriptionAndNotifyStrategy,omitempty"`
}

func (s GetSubscriptionAndNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSubscriptionAndNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *GetSubscriptionAndNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSubscriptionAndNotifyStrategyResponseBody) GetSubscriptionAndNotifyStrategy() *SubscriptionAndNotifyStrategyForView {
	return s.SubscriptionAndNotifyStrategy
}

func (s *GetSubscriptionAndNotifyStrategyResponseBody) SetRequestId(v string) *GetSubscriptionAndNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSubscriptionAndNotifyStrategyResponseBody) SetSubscriptionAndNotifyStrategy(v *SubscriptionAndNotifyStrategyForView) *GetSubscriptionAndNotifyStrategyResponseBody {
	s.SubscriptionAndNotifyStrategy = v
	return s
}

func (s *GetSubscriptionAndNotifyStrategyResponseBody) Validate() error {
	if s.SubscriptionAndNotifyStrategy != nil {
		if err := s.SubscriptionAndNotifyStrategy.Validate(); err != nil {
			return err
		}
	}
	return nil
}
