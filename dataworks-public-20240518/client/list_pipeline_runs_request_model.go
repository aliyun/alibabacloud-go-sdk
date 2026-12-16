// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineRunsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreator(v string) *ListPipelineRunsRequest
	GetCreator() *string
	SetModifyTimeFrom(v int64) *ListPipelineRunsRequest
	GetModifyTimeFrom() *int64
	SetModifyTimeTo(v int64) *ListPipelineRunsRequest
	GetModifyTimeTo() *int64
	SetObjectId(v string) *ListPipelineRunsRequest
	GetObjectId() *string
	SetPageNumber(v int32) *ListPipelineRunsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListPipelineRunsRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListPipelineRunsRequest
	GetProjectId() *int64
	SetStatus(v string) *ListPipelineRunsRequest
	GetStatus() *string
}

type ListPipelineRunsRequest struct {
	// The creator of the deployment pipeline. This parameter is used as a filter condition.
	//
	// example:
	//
	// 110755000425****
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The lower bound of the last update time of the pipeline. The value is a UNIX timestamp in milliseconds and is inclusive. You can specify only the lower bound. If you do not specify this parameter, the lower bound is not limited. If you specify both this parameter and ModifyTimeTo, the value of this parameter must be less than or equal to the value of ModifyTimeTo. This parameter is used to filter the last update time of the pipeline and does not indicate the exact time of the production offline event.
	//
	// example:
	//
	// 1793548800000
	ModifyTimeFrom *int64 `json:"ModifyTimeFrom,omitempty" xml:"ModifyTimeFrom,omitempty"`
	// The upper bound of the last update time of the pipeline. The value is a UNIX timestamp in milliseconds and is inclusive. You can specify only the upper bound. If you do not specify this parameter, the upper bound is not limited. If you specify both this parameter and ModifyTimeFrom, the value of this parameter must be greater than or equal to the value of ModifyTimeFrom. This parameter is used to filter the last update time of the pipeline and does not indicate the exact time of the production offline event.
	//
	// example:
	//
	// 1793635200000
	ModifyTimeTo *int64 `json:"ModifyTimeTo,omitempty" xml:"ModifyTimeTo,omitempty"`
	// The ID of the deployment object.
	//
	// example:
	//
	// 860438872620113XXXX
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://workbench.data.aliyun.com/console) and go to the Workspace Management page to obtain the ID.
	//
	// This parameter specifies the DataWorks workspace in which you invoke the current API.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The current status of the deployment pipeline. This parameter is used as a filter condition.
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

func (s ListPipelineRunsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineRunsRequest) GoString() string {
	return s.String()
}

func (s *ListPipelineRunsRequest) GetCreator() *string {
	return s.Creator
}

func (s *ListPipelineRunsRequest) GetModifyTimeFrom() *int64 {
	return s.ModifyTimeFrom
}

func (s *ListPipelineRunsRequest) GetModifyTimeTo() *int64 {
	return s.ModifyTimeTo
}

func (s *ListPipelineRunsRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListPipelineRunsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListPipelineRunsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListPipelineRunsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListPipelineRunsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListPipelineRunsRequest) SetCreator(v string) *ListPipelineRunsRequest {
	s.Creator = &v
	return s
}

func (s *ListPipelineRunsRequest) SetModifyTimeFrom(v int64) *ListPipelineRunsRequest {
	s.ModifyTimeFrom = &v
	return s
}

func (s *ListPipelineRunsRequest) SetModifyTimeTo(v int64) *ListPipelineRunsRequest {
	s.ModifyTimeTo = &v
	return s
}

func (s *ListPipelineRunsRequest) SetObjectId(v string) *ListPipelineRunsRequest {
	s.ObjectId = &v
	return s
}

func (s *ListPipelineRunsRequest) SetPageNumber(v int32) *ListPipelineRunsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListPipelineRunsRequest) SetPageSize(v int32) *ListPipelineRunsRequest {
	s.PageSize = &v
	return s
}

func (s *ListPipelineRunsRequest) SetProjectId(v int64) *ListPipelineRunsRequest {
	s.ProjectId = &v
	return s
}

func (s *ListPipelineRunsRequest) SetStatus(v string) *ListPipelineRunsRequest {
	s.Status = &v
	return s
}

func (s *ListPipelineRunsRequest) Validate() error {
	return dara.Validate(s)
}
