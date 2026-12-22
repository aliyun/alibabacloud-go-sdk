// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iCreateCrossCloudImportPipelineRunAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateCrossCloudImportPipelineRunAdvanceRequest
	GetDescription() *string
	SetName(v string) *CreateCrossCloudImportPipelineRunAdvanceRequest
	GetName() *string
	SetPackageSourceObject(v io.Reader) *CreateCrossCloudImportPipelineRunAdvanceRequest
	GetPackageSourceObject() io.Reader
	SetProjectId(v int64) *CreateCrossCloudImportPipelineRunAdvanceRequest
	GetProjectId() *int64
}

type CreateCrossCloudImportPipelineRunAdvanceRequest struct {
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
	PackageSourceObject io.Reader `json:"PackageSource,omitempty" xml:"PackageSource,omitempty"`
	// The ID of the destination workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateCrossCloudImportPipelineRunAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudImportPipelineRunAdvanceRequest) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) GetName() *string {
	return s.Name
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) GetPackageSourceObject() io.Reader {
	return s.PackageSourceObject
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) SetDescription(v string) *CreateCrossCloudImportPipelineRunAdvanceRequest {
	s.Description = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) SetName(v string) *CreateCrossCloudImportPipelineRunAdvanceRequest {
	s.Name = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) SetPackageSourceObject(v io.Reader) *CreateCrossCloudImportPipelineRunAdvanceRequest {
	s.PackageSourceObject = v
	return s
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) SetProjectId(v int64) *CreateCrossCloudImportPipelineRunAdvanceRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
