// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitCmsAlertResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *InitCmsAlertResourcesRequest
	GetWorkspace() *string
}

type InitCmsAlertResourcesRequest struct {
	// The name of the workspace for which to initialize alert resources. Only English letters, digits, periods (`.`), underscores (`_`), and hyphens (`-`) are supported. If this parameter is omitted, the service searches for an existing default workspace within the scope of the requested region.
	//
	// example:
	//
	// ws-1
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s InitCmsAlertResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s InitCmsAlertResourcesRequest) GoString() string {
	return s.String()
}

func (s *InitCmsAlertResourcesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *InitCmsAlertResourcesRequest) SetWorkspace(v string) *InitCmsAlertResourcesRequest {
	s.Workspace = &v
	return s
}

func (s *InitCmsAlertResourcesRequest) Validate() error {
	return dara.Validate(s)
}
