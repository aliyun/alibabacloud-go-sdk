// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *GetNotifyStrategyRequest
	GetWorkspace() *string
}

type GetNotifyStrategyRequest struct {
	// The name of the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s GetNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *GetNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetNotifyStrategyRequest) SetWorkspace(v string) *GetNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *GetNotifyStrategyRequest) Validate() error {
	return dara.Validate(s)
}
