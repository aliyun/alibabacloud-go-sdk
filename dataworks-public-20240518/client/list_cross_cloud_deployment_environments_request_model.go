// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudDeploymentEnvironmentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListCrossCloudDeploymentEnvironmentsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListCrossCloudDeploymentEnvironmentsRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListCrossCloudDeploymentEnvironmentsRequest
	GetProjectId() *int64
}

type ListCrossCloudDeploymentEnvironmentsRequest struct {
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

func (s ListCrossCloudDeploymentEnvironmentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentEnvironmentsRequest) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentEnvironmentsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCrossCloudDeploymentEnvironmentsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCrossCloudDeploymentEnvironmentsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListCrossCloudDeploymentEnvironmentsRequest) SetPageNumber(v int32) *ListCrossCloudDeploymentEnvironmentsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsRequest) SetPageSize(v int32) *ListCrossCloudDeploymentEnvironmentsRequest {
	s.PageSize = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsRequest) SetProjectId(v int64) *ListCrossCloudDeploymentEnvironmentsRequest {
	s.ProjectId = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsRequest) Validate() error {
	return dara.Validate(s)
}
