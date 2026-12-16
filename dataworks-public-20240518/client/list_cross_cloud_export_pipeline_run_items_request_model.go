// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudExportPipelineRunItemsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportPipelineRunId(v string) *ListCrossCloudExportPipelineRunItemsRequest
	GetExportPipelineRunId() *string
	SetPageNumber(v int32) *ListCrossCloudExportPipelineRunItemsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListCrossCloudExportPipelineRunItemsRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListCrossCloudExportPipelineRunItemsRequest
	GetProjectId() *int64
}

type ListCrossCloudExportPipelineRunItemsRequest struct {
	// The ID of the export pipeline in the source workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 91bcd889-589a-4b97-94d0-5ec2c204b47c
	ExportPipelineRunId *string `json:"ExportPipelineRunId,omitempty" xml:"ExportPipelineRunId,omitempty"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the source workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListCrossCloudExportPipelineRunItemsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudExportPipelineRunItemsRequest) GoString() string {
	return s.String()
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) GetExportPipelineRunId() *string {
	return s.ExportPipelineRunId
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) SetExportPipelineRunId(v string) *ListCrossCloudExportPipelineRunItemsRequest {
	s.ExportPipelineRunId = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) SetPageNumber(v int32) *ListCrossCloudExportPipelineRunItemsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) SetPageSize(v int32) *ListCrossCloudExportPipelineRunItemsRequest {
	s.PageSize = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) SetProjectId(v int64) *ListCrossCloudExportPipelineRunItemsRequest {
	s.ProjectId = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsRequest) Validate() error {
	return dara.Validate(s)
}
