// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossCloudExportPipelineRunShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeploymentEnvironmentId(v int64) *CreateCrossCloudExportPipelineRunShrinkRequest
	GetDeploymentEnvironmentId() *int64
	SetDescription(v string) *CreateCrossCloudExportPipelineRunShrinkRequest
	GetDescription() *string
	SetName(v string) *CreateCrossCloudExportPipelineRunShrinkRequest
	GetName() *string
	SetObjectIdsShrink(v string) *CreateCrossCloudExportPipelineRunShrinkRequest
	GetObjectIdsShrink() *string
	SetProjectId(v int64) *CreateCrossCloudExportPipelineRunShrinkRequest
	GetProjectId() *int64
}

type CreateCrossCloudExportPipelineRunShrinkRequest struct {
	// The cross-cloud deployment environment ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 101
	DeploymentEnvironmentId *int64 `json:"DeploymentEnvironmentId,omitempty" xml:"DeploymentEnvironmentId,omitempty"`
	// The release notes.
	//
	// example:
	//
	// Export premium statistics
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the deployment package.
	//
	// This parameter is required.
	//
	// example:
	//
	// SIT to UAT
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The IDs of the top-level objects in the source workspace to be published. You can specify 1 to 100 IDs at a time. Each ID must contain non-whitespace characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["8600000000000000001"]
	ObjectIdsShrink *string `json:"ObjectIds,omitempty" xml:"ObjectIds,omitempty"`
	// The source workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateCrossCloudExportPipelineRunShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudExportPipelineRunShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) GetDeploymentEnvironmentId() *int64 {
	return s.DeploymentEnvironmentId
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) GetObjectIdsShrink() *string {
	return s.ObjectIdsShrink
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) SetDeploymentEnvironmentId(v int64) *CreateCrossCloudExportPipelineRunShrinkRequest {
	s.DeploymentEnvironmentId = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) SetDescription(v string) *CreateCrossCloudExportPipelineRunShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) SetName(v string) *CreateCrossCloudExportPipelineRunShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) SetObjectIdsShrink(v string) *CreateCrossCloudExportPipelineRunShrinkRequest {
	s.ObjectIdsShrink = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) SetProjectId(v int64) *CreateCrossCloudExportPipelineRunShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunShrinkRequest) Validate() error {
	return dara.Validate(s)
}
