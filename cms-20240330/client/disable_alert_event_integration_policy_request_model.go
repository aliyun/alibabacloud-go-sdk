// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableAlertEventIntegrationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DisableAlertEventIntegrationPolicyRequest
	GetWorkspace() *string
}

type DisableAlertEventIntegrationPolicyRequest struct {
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DisableAlertEventIntegrationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableAlertEventIntegrationPolicyRequest) GoString() string {
	return s.String()
}

func (s *DisableAlertEventIntegrationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DisableAlertEventIntegrationPolicyRequest) SetWorkspace(v string) *DisableAlertEventIntegrationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *DisableAlertEventIntegrationPolicyRequest) Validate() error {
	return dara.Validate(s)
}
