// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DeleteNotifyStrategyRequest
	GetWorkspace() *string
}

type DeleteNotifyStrategyRequest struct {
	// The identifier of the workspace to which the notification policy to be deleted belongs.
	//
	// example:
	//
	// test-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DeleteNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *DeleteNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DeleteNotifyStrategyRequest) SetWorkspace(v string) *DeleteNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *DeleteNotifyStrategyRequest) Validate() error {
	return dara.Validate(s)
}
