// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableTransformerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DisableTransformerRequest
	GetWorkspace() *string
}

type DisableTransformerRequest struct {
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DisableTransformerRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableTransformerRequest) GoString() string {
	return s.String()
}

func (s *DisableTransformerRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DisableTransformerRequest) SetWorkspace(v string) *DisableTransformerRequest {
	s.Workspace = &v
	return s
}

func (s *DisableTransformerRequest) Validate() error {
	return dara.Validate(s)
}
