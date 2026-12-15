// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableNotifyStrategyResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetNotifyStrategyId(v string) *EnableNotifyStrategyResponseBody
  GetNotifyStrategyId() *string 
  SetRequestId(v string) *EnableNotifyStrategyResponseBody
  GetRequestId() *string 
}

type EnableNotifyStrategyResponseBody struct {
  // The UUID of the notification policy.
  // 
  // example:
  // 
  // 12312-31-23-123-1-23123
  NotifyStrategyId *string `json:"notifyStrategyId,omitempty" xml:"notifyStrategyId,omitempty"`
  // Id of the request
  // 
  // example:
  // 
  // 0CEC5375-C554-562B-A65F-***
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s EnableNotifyStrategyResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableNotifyStrategyResponseBody) GoString() string {
  return s.String()
}

func (s *EnableNotifyStrategyResponseBody) GetNotifyStrategyId() *string  {
  return s.NotifyStrategyId
}

func (s *EnableNotifyStrategyResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableNotifyStrategyResponseBody) SetNotifyStrategyId(v string) *EnableNotifyStrategyResponseBody {
  s.NotifyStrategyId = &v
  return s
}

func (s *EnableNotifyStrategyResponseBody) SetRequestId(v string) *EnableNotifyStrategyResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableNotifyStrategyResponseBody) Validate() error {
  return dara.Validate(s)
}

