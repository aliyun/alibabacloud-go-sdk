// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecPipelineRunStageRequest interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *ExecPipelineRunStageRequest
  GetCode() *string 
  SetId(v string) *ExecPipelineRunStageRequest
  GetId() *string 
  SetProjectId(v int64) *ExecPipelineRunStageRequest
  GetProjectId() *int64 
  SetSkip(v bool) *ExecPipelineRunStageRequest
  GetSkip() *bool 
}

type ExecPipelineRunStageRequest struct {
  // The code of the deployment pipeline stage. For more information, see the response of the GetPipelineRun operation.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // DEV_CHECK
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The unique identifier of the deployment pipeline.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // a7ef0634-20ec-4a7c-a214-54020f91XXXX
  Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
  // The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://workbench.data.aliyun.com/console) and go to the Workspace Configuration page to obtain the workspace ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 10000
  ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
  // Specifies whether to skip the DeleteNode stage. A value of true indicates that the deletion is skipped and the node is retained. A value of false or no value indicates that the original logic is executed. This parameter takes effect only for the DeleteNode stage.
  // 
  // example:
  // 
  // false
  Skip *bool `json:"Skip,omitempty" xml:"Skip,omitempty"`
}

func (s ExecPipelineRunStageRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecPipelineRunStageRequest) GoString() string {
  return s.String()
}

func (s *ExecPipelineRunStageRequest) GetCode() *string  {
  return s.Code
}

func (s *ExecPipelineRunStageRequest) GetId() *string  {
  return s.Id
}

func (s *ExecPipelineRunStageRequest) GetProjectId() *int64  {
  return s.ProjectId
}

func (s *ExecPipelineRunStageRequest) GetSkip() *bool  {
  return s.Skip
}

func (s *ExecPipelineRunStageRequest) SetCode(v string) *ExecPipelineRunStageRequest {
  s.Code = &v
  return s
}

func (s *ExecPipelineRunStageRequest) SetId(v string) *ExecPipelineRunStageRequest {
  s.Id = &v
  return s
}

func (s *ExecPipelineRunStageRequest) SetProjectId(v int64) *ExecPipelineRunStageRequest {
  s.ProjectId = &v
  return s
}

func (s *ExecPipelineRunStageRequest) SetSkip(v bool) *ExecPipelineRunStageRequest {
  s.Skip = &v
  return s
}

func (s *ExecPipelineRunStageRequest) Validate() error {
  return dara.Validate(s)
}

