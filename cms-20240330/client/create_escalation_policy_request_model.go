// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEscalationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *IncidentEscalationPolicyForModify) *CreateEscalationPolicyRequest
	GetBody() *IncidentEscalationPolicyForModify
	SetWorkspace(v string) *CreateEscalationPolicyRequest
	GetWorkspace() *string
}

type CreateEscalationPolicyRequest struct {
	Body *IncidentEscalationPolicyForModify `json:"body,omitempty" xml:"body,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateEscalationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateEscalationPolicyRequest) GoString() string {
	return s.String()
}

func (s *CreateEscalationPolicyRequest) GetBody() *IncidentEscalationPolicyForModify {
	return s.Body
}

func (s *CreateEscalationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateEscalationPolicyRequest) SetBody(v *IncidentEscalationPolicyForModify) *CreateEscalationPolicyRequest {
	s.Body = v
	return s
}

func (s *CreateEscalationPolicyRequest) SetWorkspace(v string) *CreateEscalationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *CreateEscalationPolicyRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
