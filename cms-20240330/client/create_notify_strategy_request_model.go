// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *NotifyStrategyForModify) *CreateNotifyStrategyRequest
	GetBody() *NotifyStrategyForModify
	SetWorkspace(v string) *CreateNotifyStrategyRequest
	GetWorkspace() *string
}

type CreateNotifyStrategyRequest struct {
	// The request body.
	Body *NotifyStrategyForModify `json:"body,omitempty" xml:"body,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *CreateNotifyStrategyRequest) GetBody() *NotifyStrategyForModify {
	return s.Body
}

func (s *CreateNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateNotifyStrategyRequest) SetBody(v *NotifyStrategyForModify) *CreateNotifyStrategyRequest {
	s.Body = v
	return s
}

func (s *CreateNotifyStrategyRequest) SetWorkspace(v string) *CreateNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *CreateNotifyStrategyRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
