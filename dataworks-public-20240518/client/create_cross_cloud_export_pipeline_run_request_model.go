// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossCloudExportPipelineRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeploymentEnvironmentId(v int64) *CreateCrossCloudExportPipelineRunRequest
	GetDeploymentEnvironmentId() *int64
	SetDescription(v string) *CreateCrossCloudExportPipelineRunRequest
	GetDescription() *string
	SetName(v string) *CreateCrossCloudExportPipelineRunRequest
	GetName() *string
	SetObjectIds(v []*string) *CreateCrossCloudExportPipelineRunRequest
	GetObjectIds() []*string
	SetProjectId(v int64) *CreateCrossCloudExportPipelineRunRequest
	GetProjectId() *int64
}

type CreateCrossCloudExportPipelineRunRequest struct {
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
	ObjectIds []*string `json:"ObjectIds,omitempty" xml:"ObjectIds,omitempty" type:"Repeated"`
	// The source workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateCrossCloudExportPipelineRunRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudExportPipelineRunRequest) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudExportPipelineRunRequest) GetDeploymentEnvironmentId() *int64 {
	return s.DeploymentEnvironmentId
}

func (s *CreateCrossCloudExportPipelineRunRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateCrossCloudExportPipelineRunRequest) GetName() *string {
	return s.Name
}

func (s *CreateCrossCloudExportPipelineRunRequest) GetObjectIds() []*string {
	return s.ObjectIds
}

func (s *CreateCrossCloudExportPipelineRunRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateCrossCloudExportPipelineRunRequest) SetDeploymentEnvironmentId(v int64) *CreateCrossCloudExportPipelineRunRequest {
	s.DeploymentEnvironmentId = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunRequest) SetDescription(v string) *CreateCrossCloudExportPipelineRunRequest {
	s.Description = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunRequest) SetName(v string) *CreateCrossCloudExportPipelineRunRequest {
	s.Name = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunRequest) SetObjectIds(v []*string) *CreateCrossCloudExportPipelineRunRequest {
	s.ObjectIds = v
	return s
}

func (s *CreateCrossCloudExportPipelineRunRequest) SetProjectId(v int64) *CreateCrossCloudExportPipelineRunRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunRequest) Validate() error {
	return dara.Validate(s)
}
