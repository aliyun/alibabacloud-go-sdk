// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAlertEventIntegrationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *AlertEventIntegrationPolicyForModify) *CreateAlertEventIntegrationPolicyRequest
	GetBody() *AlertEventIntegrationPolicyForModify
	SetWorkspace(v string) *CreateAlertEventIntegrationPolicyRequest
	GetWorkspace() *string
}

type CreateAlertEventIntegrationPolicyRequest struct {
	// The request body.
	Body *AlertEventIntegrationPolicyForModify `json:"body,omitempty" xml:"body,omitempty"`
	// The name of the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateAlertEventIntegrationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertEventIntegrationPolicyRequest) GoString() string {
	return s.String()
}

func (s *CreateAlertEventIntegrationPolicyRequest) GetBody() *AlertEventIntegrationPolicyForModify {
	return s.Body
}

func (s *CreateAlertEventIntegrationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateAlertEventIntegrationPolicyRequest) SetBody(v *AlertEventIntegrationPolicyForModify) *CreateAlertEventIntegrationPolicyRequest {
	s.Body = v
	return s
}

func (s *CreateAlertEventIntegrationPolicyRequest) SetWorkspace(v string) *CreateAlertEventIntegrationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *CreateAlertEventIntegrationPolicyRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
