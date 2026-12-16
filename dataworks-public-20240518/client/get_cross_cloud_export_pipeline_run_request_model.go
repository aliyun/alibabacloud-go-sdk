// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossCloudExportPipelineRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportPipelineRunId(v string) *GetCrossCloudExportPipelineRunRequest
	GetExportPipelineRunId() *string
	SetProjectId(v int64) *GetCrossCloudExportPipelineRunRequest
	GetProjectId() *int64
}

type GetCrossCloudExportPipelineRunRequest struct {
	// The ID of the export run in the source workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 91bcd889-589a-4b97-94d0-5ec2c204b47c
	ExportPipelineRunId *string `json:"ExportPipelineRunId,omitempty" xml:"ExportPipelineRunId,omitempty"`
	// The ID of the source workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetCrossCloudExportPipelineRunRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCrossCloudExportPipelineRunRequest) GoString() string {
	return s.String()
}

func (s *GetCrossCloudExportPipelineRunRequest) GetExportPipelineRunId() *string {
	return s.ExportPipelineRunId
}

func (s *GetCrossCloudExportPipelineRunRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetCrossCloudExportPipelineRunRequest) SetExportPipelineRunId(v string) *GetCrossCloudExportPipelineRunRequest {
	s.ExportPipelineRunId = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunRequest) SetProjectId(v int64) *GetCrossCloudExportPipelineRunRequest {
	s.ProjectId = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunRequest) Validate() error {
	return dara.Validate(s)
}
