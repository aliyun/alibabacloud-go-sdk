// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertEventIntegrationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *GetAlertEventIntegrationPolicyRequest
	GetWorkspace() *string
}

type GetAlertEventIntegrationPolicyRequest struct {
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetAlertEventIntegrationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAlertEventIntegrationPolicyRequest) GoString() string {
	return s.String()
}

func (s *GetAlertEventIntegrationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetAlertEventIntegrationPolicyRequest) SetWorkspace(v string) *GetAlertEventIntegrationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *GetAlertEventIntegrationPolicyRequest) Validate() error {
	return dara.Validate(s)
}
