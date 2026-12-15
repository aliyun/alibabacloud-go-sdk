// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableNotifyStrategyRequest interface {
  dara.Model
  String() string
  GoString() string
  SetWorkspace(v string) *EnableNotifyStrategyRequest
  GetWorkspace() *string 
}

type EnableNotifyStrategyRequest struct {
  // The name of the workspace.
  // 
  // example:
  // 
  // workspace-test
  Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s EnableNotifyStrategyRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableNotifyStrategyRequest) GoString() string {
  return s.String()
}

func (s *EnableNotifyStrategyRequest) GetWorkspace() *string  {
  return s.Workspace
}

func (s *EnableNotifyStrategyRequest) SetWorkspace(v string) *EnableNotifyStrategyRequest {
  s.Workspace = &v
  return s
}

func (s *EnableNotifyStrategyRequest) Validate() error {
  return dara.Validate(s)
}

