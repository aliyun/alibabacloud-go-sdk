// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountIntegrationEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *CountIntegrationEventRequest
	GetWorkspace() *string
}

type CountIntegrationEventRequest struct {
	// The name of the workspace where the integration access policy resides.
	//
	// example:
	//
	// default-cms-0000000000000000-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CountIntegrationEventRequest) String() string {
	return dara.Prettify(s)
}

func (s CountIntegrationEventRequest) GoString() string {
	return s.String()
}

func (s *CountIntegrationEventRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CountIntegrationEventRequest) SetWorkspace(v string) *CountIntegrationEventRequest {
	s.Workspace = &v
	return s
}

func (s *CountIntegrationEventRequest) Validate() error {
	return dara.Validate(s)
}
