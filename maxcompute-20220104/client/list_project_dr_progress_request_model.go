// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectDrProgressRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int64) *ListProjectDrProgressRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListProjectDrProgressRequest
	GetPageSize() *int64
	SetProjectName(v string) *ListProjectDrProgressRequest
	GetProjectName() *string
	SetRegion(v string) *ListProjectDrProgressRequest
	GetRegion() *string
}

type ListProjectDrProgressRequest struct {
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The maximum number of entries to return per page. Default value: 10. The value must be greater than 0. If the value exceeds 50, the system uses 50.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// Filters projects by name using fuzzy match. For example, if you specify sales, the system matches demo_sales_prod. If you omit this parameter, the system queries eligible projects in the current tenant and region.
	//
	// example:
	//
	// sales
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The region of the projects to query. The server obtains the region from the request context. You can omit this parameter.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
}

func (s ListProjectDrProgressRequest) String() string {
	return dara.Prettify(s)
}

func (s ListProjectDrProgressRequest) GoString() string {
	return s.String()
}

func (s *ListProjectDrProgressRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListProjectDrProgressRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListProjectDrProgressRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListProjectDrProgressRequest) GetRegion() *string {
	return s.Region
}

func (s *ListProjectDrProgressRequest) SetPageNumber(v int64) *ListProjectDrProgressRequest {
	s.PageNumber = &v
	return s
}

func (s *ListProjectDrProgressRequest) SetPageSize(v int64) *ListProjectDrProgressRequest {
	s.PageSize = &v
	return s
}

func (s *ListProjectDrProgressRequest) SetProjectName(v string) *ListProjectDrProgressRequest {
	s.ProjectName = &v
	return s
}

func (s *ListProjectDrProgressRequest) SetRegion(v string) *ListProjectDrProgressRequest {
	s.Region = &v
	return s
}

func (s *ListProjectDrProgressRequest) Validate() error {
	return dara.Validate(s)
}
