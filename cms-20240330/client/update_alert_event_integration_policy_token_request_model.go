// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertEventIntegrationPolicyTokenRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *UpdateAlertEventIntegrationPolicyTokenRequest
	GetWorkspace() *string
}

type UpdateAlertEventIntegrationPolicyTokenRequest struct {
	// The workspace name.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateAlertEventIntegrationPolicyTokenRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertEventIntegrationPolicyTokenRequest) GoString() string {
	return s.String()
}

func (s *UpdateAlertEventIntegrationPolicyTokenRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateAlertEventIntegrationPolicyTokenRequest) SetWorkspace(v string) *UpdateAlertEventIntegrationPolicyTokenRequest {
	s.Workspace = &v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyTokenRequest) Validate() error {
	return dara.Validate(s)
}
