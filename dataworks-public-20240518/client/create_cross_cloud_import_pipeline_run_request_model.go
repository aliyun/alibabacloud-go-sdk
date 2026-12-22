// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossCloudImportPipelineRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateCrossCloudImportPipelineRunRequest
	GetDescription() *string
	SetName(v string) *CreateCrossCloudImportPipelineRunRequest
	GetName() *string
	SetPackageSource(v string) *CreateCrossCloudImportPipelineRunRequest
	GetPackageSource() *string
	SetProjectId(v int64) *CreateCrossCloudImportPipelineRunRequest
	GetProjectId() *int64
}

type CreateCrossCloudImportPipelineRunRequest struct {
	// The release notes.
	//
	// example:
	//
	// Publish premium statistics
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the release package.
	//
	// This parameter is required.
	//
	// example:
	//
	// SIT to UAT
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The HTTP or HTTPS OSS download URL of the release package that can be read by the destination workspace. The URL can contain up to 4,096 characters, including signature parameters. You can also pass a local release package file stream by using the file upload method of the SDK.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/package.zip
	PackageSource *string `json:"PackageSource,omitempty" xml:"PackageSource,omitempty"`
	// The ID of the destination workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateCrossCloudImportPipelineRunRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudImportPipelineRunRequest) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudImportPipelineRunRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateCrossCloudImportPipelineRunRequest) GetName() *string {
	return s.Name
}

func (s *CreateCrossCloudImportPipelineRunRequest) GetPackageSource() *string {
	return s.PackageSource
}

func (s *CreateCrossCloudImportPipelineRunRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateCrossCloudImportPipelineRunRequest) SetDescription(v string) *CreateCrossCloudImportPipelineRunRequest {
	s.Description = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunRequest) SetName(v string) *CreateCrossCloudImportPipelineRunRequest {
	s.Name = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunRequest) SetPackageSource(v string) *CreateCrossCloudImportPipelineRunRequest {
	s.PackageSource = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunRequest) SetProjectId(v int64) *CreateCrossCloudImportPipelineRunRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunRequest) Validate() error {
	return dara.Validate(s)
}
