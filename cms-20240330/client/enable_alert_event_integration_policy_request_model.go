// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableAlertEventIntegrationPolicyRequest interface {
  dara.Model
  String() string
  GoString() string
  SetWorkspace(v string) *EnableAlertEventIntegrationPolicyRequest
  GetWorkspace() *string 
}

type EnableAlertEventIntegrationPolicyRequest struct {
  // The name of the workspace.
  // 
  // example:
  // 
  // workspace-test
  Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s EnableAlertEventIntegrationPolicyRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableAlertEventIntegrationPolicyRequest) GoString() string {
  return s.String()
}

func (s *EnableAlertEventIntegrationPolicyRequest) GetWorkspace() *string  {
  return s.Workspace
}

func (s *EnableAlertEventIntegrationPolicyRequest) SetWorkspace(v string) *EnableAlertEventIntegrationPolicyRequest {
  s.Workspace = &v
  return s
}

func (s *EnableAlertEventIntegrationPolicyRequest) Validate() error {
  return dara.Validate(s)
}

