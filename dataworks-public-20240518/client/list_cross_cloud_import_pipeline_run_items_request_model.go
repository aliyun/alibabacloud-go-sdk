// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudImportPipelineRunItemsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImportPipelineRunId(v string) *ListCrossCloudImportPipelineRunItemsRequest
	GetImportPipelineRunId() *string
	SetPageNumber(v int32) *ListCrossCloudImportPipelineRunItemsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListCrossCloudImportPipelineRunItemsRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListCrossCloudImportPipelineRunItemsRequest
	GetProjectId() *int64
}

type ListCrossCloudImportPipelineRunItemsRequest struct {
	// The ID of the import pipeline run in the destination workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// d4ac6c7f-bd3a-42a9-8ed1-c17efa3ef656
	ImportPipelineRunId *string `json:"ImportPipelineRunId,omitempty" xml:"ImportPipelineRunId,omitempty"`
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
	// The ID of the destination workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListCrossCloudImportPipelineRunItemsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudImportPipelineRunItemsRequest) GoString() string {
	return s.String()
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) GetImportPipelineRunId() *string {
	return s.ImportPipelineRunId
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) SetImportPipelineRunId(v string) *ListCrossCloudImportPipelineRunItemsRequest {
	s.ImportPipelineRunId = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) SetPageNumber(v int32) *ListCrossCloudImportPipelineRunItemsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) SetPageSize(v int32) *ListCrossCloudImportPipelineRunItemsRequest {
	s.PageSize = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) SetProjectId(v int64) *ListCrossCloudImportPipelineRunItemsRequest {
	s.ProjectId = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsRequest) Validate() error {
	return dara.Validate(s)
}
