// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossCloudImportPipelineRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImportPipelineRunId(v string) *GetCrossCloudImportPipelineRunRequest
	GetImportPipelineRunId() *string
	SetProjectId(v int64) *GetCrossCloudImportPipelineRunRequest
	GetProjectId() *int64
}

type GetCrossCloudImportPipelineRunRequest struct {
	// The ID of the import pipeline run in the destination workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// d4ac6c7f-bd3a-42a9-8ed1-c17efa3ef656
	ImportPipelineRunId *string `json:"ImportPipelineRunId,omitempty" xml:"ImportPipelineRunId,omitempty"`
	// The ID of the destination workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetCrossCloudImportPipelineRunRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCrossCloudImportPipelineRunRequest) GoString() string {
	return s.String()
}

func (s *GetCrossCloudImportPipelineRunRequest) GetImportPipelineRunId() *string {
	return s.ImportPipelineRunId
}

func (s *GetCrossCloudImportPipelineRunRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetCrossCloudImportPipelineRunRequest) SetImportPipelineRunId(v string) *GetCrossCloudImportPipelineRunRequest {
	s.ImportPipelineRunId = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunRequest) SetProjectId(v int64) *GetCrossCloudImportPipelineRunRequest {
	s.ProjectId = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunRequest) Validate() error {
	return dara.Validate(s)
}
