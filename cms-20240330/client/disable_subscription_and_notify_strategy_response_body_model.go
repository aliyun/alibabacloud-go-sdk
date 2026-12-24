// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSubscriptionAndNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DisableSubscriptionAndNotifyStrategyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DisableSubscriptionAndNotifyStrategyResponseBody
	GetSuccess() *bool
	SetUuid(v string) *DisableSubscriptionAndNotifyStrategyResponseBody
	GetUuid() *string
}

type DisableSubscriptionAndNotifyStrategyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 36A2F6BC-29D8-40E3-A42F-5B19D7CBE2AF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the disable operation is successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The ID of the disabled subscription and notification policy, which is the same as the uuid in the request path.
	//
	// example:
	//
	// 9e1a5a7f03ad4ec39c1fbc0846e77a21
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s DisableSubscriptionAndNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableSubscriptionAndNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *DisableSubscriptionAndNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableSubscriptionAndNotifyStrategyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DisableSubscriptionAndNotifyStrategyResponseBody) GetUuid() *string {
	return s.Uuid
}

func (s *DisableSubscriptionAndNotifyStrategyResponseBody) SetRequestId(v string) *DisableSubscriptionAndNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableSubscriptionAndNotifyStrategyResponseBody) SetSuccess(v bool) *DisableSubscriptionAndNotifyStrategyResponseBody {
	s.Success = &v
	return s
}

func (s *DisableSubscriptionAndNotifyStrategyResponseBody) SetUuid(v string) *DisableSubscriptionAndNotifyStrategyResponseBody {
	s.Uuid = &v
	return s
}

func (s *DisableSubscriptionAndNotifyStrategyResponseBody) Validate() error {
	return dara.Validate(s)
}
