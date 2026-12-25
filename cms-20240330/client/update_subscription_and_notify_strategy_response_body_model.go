// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSubscriptionAndNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateSubscriptionAndNotifyStrategyResponseBody
	GetRequestId() *string
	SetSubscriptionAndNotifyStrategy(v *SubscriptionAndNotifyStrategyForView) *UpdateSubscriptionAndNotifyStrategyResponseBody
	GetSubscriptionAndNotifyStrategy() *SubscriptionAndNotifyStrategyForView
}

type UpdateSubscriptionAndNotifyStrategyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 3F81A2C7-0D6E-5B24-8A93-71B6C20E419F
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The updated subscription and notification policy.
	SubscriptionAndNotifyStrategy *SubscriptionAndNotifyStrategyForView `json:"subscriptionAndNotifyStrategy,omitempty" xml:"subscriptionAndNotifyStrategy,omitempty"`
}

func (s UpdateSubscriptionAndNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSubscriptionAndNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSubscriptionAndNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSubscriptionAndNotifyStrategyResponseBody) GetSubscriptionAndNotifyStrategy() *SubscriptionAndNotifyStrategyForView {
	return s.SubscriptionAndNotifyStrategy
}

func (s *UpdateSubscriptionAndNotifyStrategyResponseBody) SetRequestId(v string) *UpdateSubscriptionAndNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSubscriptionAndNotifyStrategyResponseBody) SetSubscriptionAndNotifyStrategy(v *SubscriptionAndNotifyStrategyForView) *UpdateSubscriptionAndNotifyStrategyResponseBody {
	s.SubscriptionAndNotifyStrategy = v
	return s
}

func (s *UpdateSubscriptionAndNotifyStrategyResponseBody) Validate() error {
	if s.SubscriptionAndNotifyStrategy != nil {
		if err := s.SubscriptionAndNotifyStrategy.Validate(); err != nil {
			return err
		}
	}
	return nil
}
