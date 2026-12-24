// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableEscalationPolicyRequest interface {
  dara.Model
  String() string
  GoString() string
  SetWorkspace(v string) *EnableEscalationPolicyRequest
  GetWorkspace() *string 
}

type EnableEscalationPolicyRequest struct {
  // The ID of the workspace to which the upgrade policy to be enabled belongs.
  // 
  // example:
  // 
  // default-cms-1234567890123456-cn-hangzhou
  Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s EnableEscalationPolicyRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableEscalationPolicyRequest) GoString() string {
  return s.String()
}

func (s *EnableEscalationPolicyRequest) GetWorkspace() *string  {
  return s.Workspace
}

func (s *EnableEscalationPolicyRequest) SetWorkspace(v string) *EnableEscalationPolicyRequest {
  s.Workspace = &v
  return s
}

func (s *EnableEscalationPolicyRequest) Validate() error {
  return dara.Validate(s)
}

