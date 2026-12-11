// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertEventIntegrationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DeleteAlertEventIntegrationPolicyRequest
	GetWorkspace() *string
}

type DeleteAlertEventIntegrationPolicyRequest struct {
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DeleteAlertEventIntegrationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertEventIntegrationPolicyRequest) GoString() string {
	return s.String()
}

func (s *DeleteAlertEventIntegrationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DeleteAlertEventIntegrationPolicyRequest) SetWorkspace(v string) *DeleteAlertEventIntegrationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *DeleteAlertEventIntegrationPolicyRequest) Validate() error {
	return dara.Validate(s)
}
