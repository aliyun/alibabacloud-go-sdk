// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DisableNotifyStrategyRequest
	GetWorkspace() *string
}

type DisableNotifyStrategyRequest struct {
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DisableNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *DisableNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DisableNotifyStrategyRequest) SetWorkspace(v string) *DisableNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *DisableNotifyStrategyRequest) Validate() error {
	return dara.Validate(s)
}
