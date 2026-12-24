// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEscalationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DeleteEscalationPolicyRequest
	GetWorkspace() *string
}

type DeleteEscalationPolicyRequest struct {
	// The name of the workspace that contains the escalation policy to delete.
	//
	// example:
	//
	// workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DeleteEscalationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteEscalationPolicyRequest) GoString() string {
	return s.String()
}

func (s *DeleteEscalationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DeleteEscalationPolicyRequest) SetWorkspace(v string) *DeleteEscalationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *DeleteEscalationPolicyRequest) Validate() error {
	return dara.Validate(s)
}
