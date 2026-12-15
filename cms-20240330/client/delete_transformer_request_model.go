// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTransformerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DeleteTransformerRequest
	GetWorkspace() *string
}

type DeleteTransformerRequest struct {
	// The name of the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DeleteTransformerRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTransformerRequest) GoString() string {
	return s.String()
}

func (s *DeleteTransformerRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DeleteTransformerRequest) SetWorkspace(v string) *DeleteTransformerRequest {
	s.Workspace = &v
	return s
}

func (s *DeleteTransformerRequest) Validate() error {
	return dara.Validate(s)
}
