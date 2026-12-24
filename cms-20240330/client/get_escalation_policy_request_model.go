// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEscalationPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *GetEscalationPolicyRequest
	GetWorkspace() *string
}

type GetEscalationPolicyRequest struct {
	// The name of the workspace to which the upgrade policy belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetEscalationPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEscalationPolicyRequest) GoString() string {
	return s.String()
}

func (s *GetEscalationPolicyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetEscalationPolicyRequest) SetWorkspace(v string) *GetEscalationPolicyRequest {
	s.Workspace = &v
	return s
}

func (s *GetEscalationPolicyRequest) Validate() error {
	return dara.Validate(s)
}
