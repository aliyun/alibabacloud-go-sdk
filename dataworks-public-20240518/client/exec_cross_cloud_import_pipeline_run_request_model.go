// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecCrossCloudImportPipelineRunRequest interface {
  dara.Model
  String() string
  GoString() string
  SetImportPipelineRunId(v string) *ExecCrossCloudImportPipelineRunRequest
  GetImportPipelineRunId() *string 
  SetProjectId(v int64) *ExecCrossCloudImportPipelineRunRequest
  GetProjectId() *int64 
}

type ExecCrossCloudImportPipelineRunRequest struct {
  // The ID of the import pipeline run in the target workspace.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // d4ac6c7f-bd3a-42a9-8ed1-c17efa3ef656
  ImportPipelineRunId *string `json:"ImportPipelineRunId,omitempty" xml:"ImportPipelineRunId,omitempty"`
  // The ID of the target workspace.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 20000
  ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ExecCrossCloudImportPipelineRunRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecCrossCloudImportPipelineRunRequest) GoString() string {
  return s.String()
}

func (s *ExecCrossCloudImportPipelineRunRequest) GetImportPipelineRunId() *string  {
  return s.ImportPipelineRunId
}

func (s *ExecCrossCloudImportPipelineRunRequest) GetProjectId() *int64  {
  return s.ProjectId
}

func (s *ExecCrossCloudImportPipelineRunRequest) SetImportPipelineRunId(v string) *ExecCrossCloudImportPipelineRunRequest {
  s.ImportPipelineRunId = &v
  return s
}

func (s *ExecCrossCloudImportPipelineRunRequest) SetProjectId(v int64) *ExecCrossCloudImportPipelineRunRequest {
  s.ProjectId = &v
  return s
}

func (s *ExecCrossCloudImportPipelineRunRequest) Validate() error {
  return dara.Validate(s)
}

