// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSubscriptionAndNotifyStrategyRequest interface {
  dara.Model
  String() string
  GoString() string
  SetWorkspace(v string) *EnableSubscriptionAndNotifyStrategyRequest
  GetWorkspace() *string 
}

type EnableSubscriptionAndNotifyStrategyRequest struct {
  // This parameter is required.
  // 
  // example:
  // 
  // demo-workspace
  Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s EnableSubscriptionAndNotifyStrategyRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableSubscriptionAndNotifyStrategyRequest) GoString() string {
  return s.String()
}

func (s *EnableSubscriptionAndNotifyStrategyRequest) GetWorkspace() *string  {
  return s.Workspace
}

func (s *EnableSubscriptionAndNotifyStrategyRequest) SetWorkspace(v string) *EnableSubscriptionAndNotifyStrategyRequest {
  s.Workspace = &v
  return s
}

func (s *EnableSubscriptionAndNotifyStrategyRequest) Validate() error {
  return dara.Validate(s)
}

