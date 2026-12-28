// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneNamespaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloneDeploymentWithState(v bool) *CloneNamespaceRequest
	GetCloneDeploymentWithState() *bool
	SetCloneType(v string) *CloneNamespaceRequest
	GetCloneType() *string
	SetCloneVersion(v string) *CloneNamespaceRequest
	GetCloneVersion() *string
	SetDeploymentCloneType(v string) *CloneNamespaceRequest
	GetDeploymentCloneType() *string
	SetDeploymentIds(v []*string) *CloneNamespaceRequest
	GetDeploymentIds() []*string
	SetErrorHandlingMode(v string) *CloneNamespaceRequest
	GetErrorHandlingMode() *string
	SetRegion(v string) *CloneNamespaceRequest
	GetRegion() *string
	SetRunningStreamDeploymentCloneMode(v string) *CloneNamespaceRequest
	GetRunningStreamDeploymentCloneMode() *string
	SetSelectedCloneTypes(v []*string) *CloneNamespaceRequest
	GetSelectedCloneTypes() []*string
	SetSourceInstanceId(v string) *CloneNamespaceRequest
	GetSourceInstanceId() *string
	SetSourceNamespace(v string) *CloneNamespaceRequest
	GetSourceNamespace() *string
	SetTargetInstanceId(v string) *CloneNamespaceRequest
	GetTargetInstanceId() *string
	SetTargetNamespace(v string) *CloneNamespaceRequest
	GetTargetNamespace() *string
}

type CloneNamespaceRequest struct {
	// Specifies whether to clone stream jobs with state.
	//
	// example:
	//
	// true
	CloneDeploymentWithState *bool `json:"CloneDeploymentWithState,omitempty" xml:"CloneDeploymentWithState,omitempty"`
	// The clone type.
	//
	// example:
	//
	// PART
	CloneType *string `json:"CloneType,omitempty" xml:"CloneType,omitempty"`
	// The version identifier in the clone configuration.
	//
	// example:
	//
	// V2
	CloneVersion *string `json:"CloneVersion,omitempty" xml:"CloneVersion,omitempty"`
	// The deployment clone type. Valid values: ALL, PART.
	//
	// example:
	//
	// ALL
	DeploymentCloneType *string `json:"DeploymentCloneType,omitempty" xml:"DeploymentCloneType,omitempty"`
	// The IDs of the deployed jobs to clone.
	DeploymentIds []*string `json:"DeploymentIds,omitempty" xml:"DeploymentIds,omitempty" type:"Repeated"`
	// The error handling policy for cloning failures.
	//
	// example:
	//
	// SKIP
	ErrorHandlingMode *string `json:"ErrorHandlingMode,omitempty" xml:"ErrorHandlingMode,omitempty"`
	// The region ID of the source and destination workspaces.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The clone mode for running stream jobs. Valid values: SKIP, DO_NOT_SKIP.
	//
	// example:
	//
	// SKIP
	RunningStreamDeploymentCloneMode *string `json:"RunningStreamDeploymentCloneMode,omitempty" xml:"RunningStreamDeploymentCloneMode,omitempty"`
	// The list of resource types selected for cloning.
	SelectedCloneTypes []*string `json:"SelectedCloneTypes,omitempty" xml:"SelectedCloneTypes,omitempty" type:"Repeated"`
	// The ID of the source workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// f-cn-wwo36qj****
	SourceInstanceId *string `json:"SourceInstanceId,omitempty" xml:"SourceInstanceId,omitempty"`
	// The name of the source project.
	//
	// This parameter is required.
	//
	// example:
	//
	// di-59084344584****
	SourceNamespace *string `json:"SourceNamespace,omitempty" xml:"SourceNamespace,omitempty"`
	// The ID of the destination workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// f-cn-wwo36qk****
	TargetInstanceId *string `json:"TargetInstanceId,omitempty" xml:"TargetInstanceId,omitempty"`
	// The name of the destination project.
	//
	// This parameter is required.
	//
	// example:
	//
	// di-59084344585****
	TargetNamespace *string `json:"TargetNamespace,omitempty" xml:"TargetNamespace,omitempty"`
}

func (s CloneNamespaceRequest) String() string {
	return dara.Prettify(s)
}

func (s CloneNamespaceRequest) GoString() string {
	return s.String()
}

func (s *CloneNamespaceRequest) GetCloneDeploymentWithState() *bool {
	return s.CloneDeploymentWithState
}

func (s *CloneNamespaceRequest) GetCloneType() *string {
	return s.CloneType
}

func (s *CloneNamespaceRequest) GetCloneVersion() *string {
	return s.CloneVersion
}

func (s *CloneNamespaceRequest) GetDeploymentCloneType() *string {
	return s.DeploymentCloneType
}

func (s *CloneNamespaceRequest) GetDeploymentIds() []*string {
	return s.DeploymentIds
}

func (s *CloneNamespaceRequest) GetErrorHandlingMode() *string {
	return s.ErrorHandlingMode
}

func (s *CloneNamespaceRequest) GetRegion() *string {
	return s.Region
}

func (s *CloneNamespaceRequest) GetRunningStreamDeploymentCloneMode() *string {
	return s.RunningStreamDeploymentCloneMode
}

func (s *CloneNamespaceRequest) GetSelectedCloneTypes() []*string {
	return s.SelectedCloneTypes
}

func (s *CloneNamespaceRequest) GetSourceInstanceId() *string {
	return s.SourceInstanceId
}

func (s *CloneNamespaceRequest) GetSourceNamespace() *string {
	return s.SourceNamespace
}

func (s *CloneNamespaceRequest) GetTargetInstanceId() *string {
	return s.TargetInstanceId
}

func (s *CloneNamespaceRequest) GetTargetNamespace() *string {
	return s.TargetNamespace
}

func (s *CloneNamespaceRequest) SetCloneDeploymentWithState(v bool) *CloneNamespaceRequest {
	s.CloneDeploymentWithState = &v
	return s
}

func (s *CloneNamespaceRequest) SetCloneType(v string) *CloneNamespaceRequest {
	s.CloneType = &v
	return s
}

func (s *CloneNamespaceRequest) SetCloneVersion(v string) *CloneNamespaceRequest {
	s.CloneVersion = &v
	return s
}

func (s *CloneNamespaceRequest) SetDeploymentCloneType(v string) *CloneNamespaceRequest {
	s.DeploymentCloneType = &v
	return s
}

func (s *CloneNamespaceRequest) SetDeploymentIds(v []*string) *CloneNamespaceRequest {
	s.DeploymentIds = v
	return s
}

func (s *CloneNamespaceRequest) SetErrorHandlingMode(v string) *CloneNamespaceRequest {
	s.ErrorHandlingMode = &v
	return s
}

func (s *CloneNamespaceRequest) SetRegion(v string) *CloneNamespaceRequest {
	s.Region = &v
	return s
}

func (s *CloneNamespaceRequest) SetRunningStreamDeploymentCloneMode(v string) *CloneNamespaceRequest {
	s.RunningStreamDeploymentCloneMode = &v
	return s
}

func (s *CloneNamespaceRequest) SetSelectedCloneTypes(v []*string) *CloneNamespaceRequest {
	s.SelectedCloneTypes = v
	return s
}

func (s *CloneNamespaceRequest) SetSourceInstanceId(v string) *CloneNamespaceRequest {
	s.SourceInstanceId = &v
	return s
}

func (s *CloneNamespaceRequest) SetSourceNamespace(v string) *CloneNamespaceRequest {
	s.SourceNamespace = &v
	return s
}

func (s *CloneNamespaceRequest) SetTargetInstanceId(v string) *CloneNamespaceRequest {
	s.TargetInstanceId = &v
	return s
}

func (s *CloneNamespaceRequest) SetTargetNamespace(v string) *CloneNamespaceRequest {
	s.TargetNamespace = &v
	return s
}

func (s *CloneNamespaceRequest) Validate() error {
	return dara.Validate(s)
}
