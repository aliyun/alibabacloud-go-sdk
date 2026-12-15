// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertEventIntegrationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *AlertEventIntegrationPolicyForModify) *UpdateAlertEventIntegrationPolicyRequest
	GetBody() *AlertEventIntegrationPolicyForModify
	SetWorkspace(v string) *UpdateAlertEventIntegrationPolicyRequest
	GetWorkspace() *string
}

type UpdateAlertEventIntegrationPolicyRequest struct {
	// The request body.
	Body *AlertEventIntegrationPolicyForModify `json:"body,omitempty" xml:"body,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateAlertEventIntegrationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertEventIntegrationPolicyRequest) GoString() string {
	return s.String()
}

func (s *UpdateAlertEventIntegrationPolicyRequest) GetBody() *AlertEventIntegrationPolicyForModify {
	return s.Body
}

func (s *UpdateAlertEventIntegrationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateAlertEventIntegrationPolicyRequest) SetBody(v *AlertEventIntegrationPolicyForModify) *UpdateAlertEventIntegrationPolicyRequest {
	s.Body = v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyRequest) SetWorkspace(v string) *UpdateAlertEventIntegrationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
