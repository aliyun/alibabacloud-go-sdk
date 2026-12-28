// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEscalationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *IncidentEscalationPolicyForModify) *UpdateEscalationPolicyRequest
	GetBody() *IncidentEscalationPolicyForModify
	SetWorkspace(v string) *UpdateEscalationPolicyRequest
	GetWorkspace() *string
}

type UpdateEscalationPolicyRequest struct {
	// The update configuration for the incident escalation policy. For field definitions, see `IncidentEscalationPolicyForModify`.
	Body *IncidentEscalationPolicyForModify `json:"body,omitempty" xml:"body,omitempty"`
	// The name of the workspace to which the incident escalation policy to be updated belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateEscalationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEscalationPolicyRequest) GoString() string {
	return s.String()
}

func (s *UpdateEscalationPolicyRequest) GetBody() *IncidentEscalationPolicyForModify {
	return s.Body
}

func (s *UpdateEscalationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateEscalationPolicyRequest) SetBody(v *IncidentEscalationPolicyForModify) *UpdateEscalationPolicyRequest {
	s.Body = v
	return s
}

func (s *UpdateEscalationPolicyRequest) SetWorkspace(v string) *UpdateEscalationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *UpdateEscalationPolicyRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
