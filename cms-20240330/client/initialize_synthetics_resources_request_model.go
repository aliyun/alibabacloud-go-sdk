// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitializeSyntheticsResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *InitializeSyntheticsResourcesRequest
	GetWorkspace() *string
	SetWorkspaceRegion(v string) *InitializeSyntheticsResourcesRequest
	GetWorkspaceRegion() *string
}

type InitializeSyntheticsResourcesRequest struct {
	// The name of the CloudMonitor 2.0 workspace where you want to initialize the synthetic monitoring resources.
	//
	// example:
	//
	// synthetics-demo-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
	// The ID of the Alibaba Cloud region where the destination workspace resides.
	//
	// example:
	//
	// cn-hangzhou
	WorkspaceRegion *string `json:"workspaceRegion,omitempty" xml:"workspaceRegion,omitempty"`
}

func (s InitializeSyntheticsResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s InitializeSyntheticsResourcesRequest) GoString() string {
	return s.String()
}

func (s *InitializeSyntheticsResourcesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *InitializeSyntheticsResourcesRequest) GetWorkspaceRegion() *string {
	return s.WorkspaceRegion
}

func (s *InitializeSyntheticsResourcesRequest) SetWorkspace(v string) *InitializeSyntheticsResourcesRequest {
	s.Workspace = &v
	return s
}

func (s *InitializeSyntheticsResourcesRequest) SetWorkspaceRegion(v string) *InitializeSyntheticsResourcesRequest {
	s.WorkspaceRegion = &v
	return s
}

func (s *InitializeSyntheticsResourcesRequest) Validate() error {
	return dara.Validate(s)
}
