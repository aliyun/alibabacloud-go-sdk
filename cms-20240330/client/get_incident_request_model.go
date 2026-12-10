// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIncidentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *GetIncidentRequest
	GetWorkspace() *string
}

type GetIncidentRequest struct {
	// The workspace ID.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetIncidentRequest) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentRequest) GoString() string {
	return s.String()
}

func (s *GetIncidentRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetIncidentRequest) SetWorkspace(v string) *GetIncidentRequest {
	s.Workspace = &v
	return s
}

func (s *GetIncidentRequest) Validate() error {
	return dara.Validate(s)
}
