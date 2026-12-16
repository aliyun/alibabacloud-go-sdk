// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineRunsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListPipelineRunsResponseBodyPagingInfo) *ListPipelineRunsResponseBody
	GetPagingInfo() *ListPipelineRunsResponseBodyPagingInfo
	SetRequestId(v string) *ListPipelineRunsResponseBody
	GetRequestId() *string
}

type ListPipelineRunsResponseBody struct {
	// The pagination information.
	PagingInfo *ListPipelineRunsResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The ID of the request. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 7C352CB7-CD88-50CF-9D0D-E81BDF02XXXX
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListPipelineRunsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineRunsResponseBody) GoString() string {
	return s.String()
}

func (s *ListPipelineRunsResponseBody) GetPagingInfo() *ListPipelineRunsResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListPipelineRunsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPipelineRunsResponseBody) SetPagingInfo(v *ListPipelineRunsResponseBodyPagingInfo) *ListPipelineRunsResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListPipelineRunsResponseBody) SetRequestId(v string) *ListPipelineRunsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPipelineRunsResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelineRunsResponseBodyPagingInfo struct {
	// The page number of the returned page.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of deployment pipelines.
	PipelineRuns []*ListPipelineRunsResponseBodyPagingInfoPipelineRuns `json:"PipelineRuns,omitempty" xml:"PipelineRuns,omitempty" type:"Repeated"`
	// The total number of entries that meet the filter conditions.
	//
	// example:
	//
	// 2524
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListPipelineRunsResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineRunsResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListPipelineRunsResponseBodyPagingInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListPipelineRunsResponseBodyPagingInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListPipelineRunsResponseBodyPagingInfo) GetPipelineRuns() []*ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	return s.PipelineRuns
}

func (s *ListPipelineRunsResponseBodyPagingInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListPipelineRunsResponseBodyPagingInfo) SetPageNumber(v int32) *ListPipelineRunsResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfo) SetPageSize(v int32) *ListPipelineRunsResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfo) SetPipelineRuns(v []*ListPipelineRunsResponseBodyPagingInfoPipelineRuns) *ListPipelineRunsResponseBodyPagingInfo {
	s.PipelineRuns = v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfo) SetTotalCount(v int32) *ListPipelineRunsResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfo) Validate() error {
	if s.PipelineRuns != nil {
		for _, item := range s.PipelineRuns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPipelineRunsResponseBodyPagingInfoPipelineRuns struct {
	// The timestamp when the deployment package was created.
	//
	// example:
	//
	// 1702736654000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The creator of the deployment pipeline.
	//
	// example:
	//
	// 110755000425XXXX
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The description of the deployment pipeline.
	//
	// example:
	//
	// Deployment pipeline description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the deployment pipeline.
	//
	// example:
	//
	// 097c73fe-ed6e-4fb1-b109-a5d59e46cd58
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The error message returned when an error occurs in the deployment stage.
	//
	// example:
	//
	// Error message
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The update time.
	//
	// The value is a 13-digit number, such as `1702736654000`.
	//
	// example:
	//
	// 1702736654000
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The ID of the project.
	//
	// example:
	//
	// 70199
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The list of deployment stages.
	Stages []*ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages `json:"Stages,omitempty" xml:"Stages,omitempty" type:"Repeated"`
	// The status of the deployment pipeline.
	//
	// Valid values:
	//
	// - Init: The pipeline is initialized.
	//
	// - Running: The pipeline is running.
	//
	// - Success: The pipeline succeeded.
	//
	// - Fail: The pipeline failed.
	//
	// - Termination: The pipeline is terminated.
	//
	// - Cancel: The pipeline is canceled.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListPipelineRunsResponseBodyPagingInfoPipelineRuns) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GoString() string {
	return s.String()
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetCreator() *string {
	return s.Creator
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetDescription() *string {
	return s.Description
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetId() *string {
	return s.Id
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetMessage() *string {
	return s.Message
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetStages() []*ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	return s.Stages
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) GetStatus() *string {
	return s.Status
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetCreateTime(v int64) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.CreateTime = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetCreator(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.Creator = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetDescription(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.Description = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetId(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.Id = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetMessage(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.Message = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetModifyTime(v int64) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.ModifyTime = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetProjectId(v int64) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.ProjectId = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetStages(v []*ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.Stages = v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) SetStatus(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRuns {
	s.Status = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRuns) Validate() error {
	if s.Stages != nil {
		for _, item := range s.Stages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages struct {
	// The code of the deployment stage.
	//
	// example:
	//
	// DEV_CHECK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the stage.
	//
	// example:
	//
	// Check before going online to development
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The additional supplementary information about the deployment stage.
	//
	// example:
	//
	// {"checkerList": [{"code": "BuildPackageChecker", "name": "package check"}, {"code": "NodeParentDependency", "name": "downstream dependency check"}, {"code": "NodeInProcess", "name": "offline process check"}]}
	Detail map[string]interface{} `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// The error message returned when an error occurs in the deployment stage.
	//
	// example:
	//
	// Error message
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The name of the stage.
	//
	// example:
	//
	// Check before going online to development
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the deployment stage.
	//
	// Valid values:
	//
	// - Init: The stage is initialized.
	//
	// - Running: The stage is running.
	//
	// - Success: The stage succeeded.
	//
	// - Fail: The stage failed.
	//
	// - Termination: The stage is terminated.
	//
	// - Cancel: The stage is canceled.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The step number of the deployment stage.
	//
	// example:
	//
	// 1
	Step *int32 `json:"Step,omitempty" xml:"Step,omitempty"`
	// The type of the deployment stage. This parameter classifies the operation type of the deployment stage.
	//
	// Valid values:
	//
	// - Deploy: The deployment operation.
	//
	// - Check: The check operation.
	//
	// - Offline: The offline operation.
	//
	// - Build: The build operation.
	//
	// - Delete: The delete operation.
	//
	// example:
	//
	// Check
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GoString() string {
	return s.String()
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GetCode() *string {
	return s.Code
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GetDescription() *string {
	return s.Description
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GetDetail() map[string]interface{} {
	return s.Detail
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GetMessage() *string {
	return s.Message
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GetName() *string {
	return s.Name
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GetStatus() *string {
	return s.Status
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GetStep() *int32 {
	return s.Step
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) GetType() *string {
	return s.Type
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) SetCode(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	s.Code = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) SetDescription(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	s.Description = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) SetDetail(v map[string]interface{}) *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	s.Detail = v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) SetMessage(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	s.Message = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) SetName(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	s.Name = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) SetStatus(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	s.Status = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) SetStep(v int32) *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	s.Step = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) SetType(v string) *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages {
	s.Type = &v
	return s
}

func (s *ListPipelineRunsResponseBodyPagingInfoPipelineRunsStages) Validate() error {
	return dara.Validate(s)
}
