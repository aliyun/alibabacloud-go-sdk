// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneNamespaceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloneDeploymentWithState(v bool) *CloneNamespaceShrinkRequest
	GetCloneDeploymentWithState() *bool
	SetCloneType(v string) *CloneNamespaceShrinkRequest
	GetCloneType() *string
	SetCloneVersion(v string) *CloneNamespaceShrinkRequest
	GetCloneVersion() *string
	SetDeploymentCloneType(v string) *CloneNamespaceShrinkRequest
	GetDeploymentCloneType() *string
	SetDeploymentIdsShrink(v string) *CloneNamespaceShrinkRequest
	GetDeploymentIdsShrink() *string
	SetErrorHandlingMode(v string) *CloneNamespaceShrinkRequest
	GetErrorHandlingMode() *string
	SetRegion(v string) *CloneNamespaceShrinkRequest
	GetRegion() *string
	SetRunningStreamDeploymentCloneMode(v string) *CloneNamespaceShrinkRequest
	GetRunningStreamDeploymentCloneMode() *string
	SetSelectedCloneTypesShrink(v string) *CloneNamespaceShrinkRequest
	GetSelectedCloneTypesShrink() *string
	SetSourceInstanceId(v string) *CloneNamespaceShrinkRequest
	GetSourceInstanceId() *string
	SetSourceNamespace(v string) *CloneNamespaceShrinkRequest
	GetSourceNamespace() *string
	SetTargetInstanceId(v string) *CloneNamespaceShrinkRequest
	GetTargetInstanceId() *string
	SetTargetNamespace(v string) *CloneNamespaceShrinkRequest
	GetTargetNamespace() *string
}

type CloneNamespaceShrinkRequest struct {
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
	DeploymentIdsShrink *string `json:"DeploymentIds,omitempty" xml:"DeploymentIds,omitempty"`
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
	SelectedCloneTypesShrink *string `json:"SelectedCloneTypes,omitempty" xml:"SelectedCloneTypes,omitempty"`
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

func (s CloneNamespaceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CloneNamespaceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CloneNamespaceShrinkRequest) GetCloneDeploymentWithState() *bool {
	return s.CloneDeploymentWithState
}

func (s *CloneNamespaceShrinkRequest) GetCloneType() *string {
	return s.CloneType
}

func (s *CloneNamespaceShrinkRequest) GetCloneVersion() *string {
	return s.CloneVersion
}

func (s *CloneNamespaceShrinkRequest) GetDeploymentCloneType() *string {
	return s.DeploymentCloneType
}

func (s *CloneNamespaceShrinkRequest) GetDeploymentIdsShrink() *string {
	return s.DeploymentIdsShrink
}

func (s *CloneNamespaceShrinkRequest) GetErrorHandlingMode() *string {
	return s.ErrorHandlingMode
}

func (s *CloneNamespaceShrinkRequest) GetRegion() *string {
	return s.Region
}

func (s *CloneNamespaceShrinkRequest) GetRunningStreamDeploymentCloneMode() *string {
	return s.RunningStreamDeploymentCloneMode
}

func (s *CloneNamespaceShrinkRequest) GetSelectedCloneTypesShrink() *string {
	return s.SelectedCloneTypesShrink
}

func (s *CloneNamespaceShrinkRequest) GetSourceInstanceId() *string {
	return s.SourceInstanceId
}

func (s *CloneNamespaceShrinkRequest) GetSourceNamespace() *string {
	return s.SourceNamespace
}

func (s *CloneNamespaceShrinkRequest) GetTargetInstanceId() *string {
	return s.TargetInstanceId
}

func (s *CloneNamespaceShrinkRequest) GetTargetNamespace() *string {
	return s.TargetNamespace
}

func (s *CloneNamespaceShrinkRequest) SetCloneDeploymentWithState(v bool) *CloneNamespaceShrinkRequest {
	s.CloneDeploymentWithState = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetCloneType(v string) *CloneNamespaceShrinkRequest {
	s.CloneType = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetCloneVersion(v string) *CloneNamespaceShrinkRequest {
	s.CloneVersion = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetDeploymentCloneType(v string) *CloneNamespaceShrinkRequest {
	s.DeploymentCloneType = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetDeploymentIdsShrink(v string) *CloneNamespaceShrinkRequest {
	s.DeploymentIdsShrink = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetErrorHandlingMode(v string) *CloneNamespaceShrinkRequest {
	s.ErrorHandlingMode = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetRegion(v string) *CloneNamespaceShrinkRequest {
	s.Region = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetRunningStreamDeploymentCloneMode(v string) *CloneNamespaceShrinkRequest {
	s.RunningStreamDeploymentCloneMode = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetSelectedCloneTypesShrink(v string) *CloneNamespaceShrinkRequest {
	s.SelectedCloneTypesShrink = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetSourceInstanceId(v string) *CloneNamespaceShrinkRequest {
	s.SourceInstanceId = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetSourceNamespace(v string) *CloneNamespaceShrinkRequest {
	s.SourceNamespace = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetTargetInstanceId(v string) *CloneNamespaceShrinkRequest {
	s.TargetInstanceId = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) SetTargetNamespace(v string) *CloneNamespaceShrinkRequest {
	s.TargetNamespace = &v
	return s
}

func (s *CloneNamespaceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
