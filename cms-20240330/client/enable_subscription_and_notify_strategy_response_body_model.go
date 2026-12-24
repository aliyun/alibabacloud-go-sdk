// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSubscriptionAndNotifyStrategyResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetRequestId(v string) *EnableSubscriptionAndNotifyStrategyResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *EnableSubscriptionAndNotifyStrategyResponseBody
  GetSuccess() *bool 
  SetUuid(v string) *EnableSubscriptionAndNotifyStrategyResponseBody
  GetUuid() *string 
}

type EnableSubscriptionAndNotifyStrategyResponseBody struct {
  // example:
  // 
  // a5197a2c-3b8e-41d6-9f2c-6a907f34b528
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
  Success *bool `json:"success,omitempty" xml:"success,omitempty"`
  // 已启用的 SNS uuid
  // 
  // example:
  // 
  // 4f9c63bd08da4ec4b6ee1df0a9b7c152
  Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s EnableSubscriptionAndNotifyStrategyResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableSubscriptionAndNotifyStrategyResponseBody) GoString() string {
  return s.String()
}

func (s *EnableSubscriptionAndNotifyStrategyResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableSubscriptionAndNotifyStrategyResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *EnableSubscriptionAndNotifyStrategyResponseBody) GetUuid() *string  {
  return s.Uuid
}

func (s *EnableSubscriptionAndNotifyStrategyResponseBody) SetRequestId(v string) *EnableSubscriptionAndNotifyStrategyResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableSubscriptionAndNotifyStrategyResponseBody) SetSuccess(v bool) *EnableSubscriptionAndNotifyStrategyResponseBody {
  s.Success = &v
  return s
}

func (s *EnableSubscriptionAndNotifyStrategyResponseBody) SetUuid(v string) *EnableSubscriptionAndNotifyStrategyResponseBody {
  s.Uuid = &v
  return s
}

func (s *EnableSubscriptionAndNotifyStrategyResponseBody) Validate() error {
  return dara.Validate(s)
}

