// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableEscalationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DisableEscalationPolicyRequest
	GetWorkspace() *string
}

type DisableEscalationPolicyRequest struct {
	// The name of the workspace where the upgrade policy is located.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DisableEscalationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableEscalationPolicyRequest) GoString() string {
	return s.String()
}

func (s *DisableEscalationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DisableEscalationPolicyRequest) SetWorkspace(v string) *DisableEscalationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *DisableEscalationPolicyRequest) Validate() error {
	return dara.Validate(s)
}
