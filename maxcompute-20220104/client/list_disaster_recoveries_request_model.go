// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int64) *ListDisasterRecoveriesRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListDisasterRecoveriesRequest
	GetPageSize() *int64
	SetProjectName(v string) *ListDisasterRecoveriesRequest
	GetProjectName() *string
	SetRegion(v string) *ListDisasterRecoveriesRequest
	GetRegion() *string
}

type ListDisasterRecoveriesRequest struct {
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The maximum number of projects to return per page. Default value: 10. The value must be greater than 0. If the value exceeds 50, it is processed as 50.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The project name for fuzzy filtering. If omitted, all matching projects are queried.
	//
	// example:
	//
	// sales
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The region ID. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
}

func (s ListDisasterRecoveriesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveriesRequest) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveriesRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDisasterRecoveriesRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDisasterRecoveriesRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListDisasterRecoveriesRequest) GetRegion() *string {
	return s.Region
}

func (s *ListDisasterRecoveriesRequest) SetPageNumber(v int64) *ListDisasterRecoveriesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListDisasterRecoveriesRequest) SetPageSize(v int64) *ListDisasterRecoveriesRequest {
	s.PageSize = &v
	return s
}

func (s *ListDisasterRecoveriesRequest) SetProjectName(v string) *ListDisasterRecoveriesRequest {
	s.ProjectName = &v
	return s
}

func (s *ListDisasterRecoveriesRequest) SetRegion(v string) *ListDisasterRecoveriesRequest {
	s.Region = &v
	return s
}

func (s *ListDisasterRecoveriesRequest) Validate() error {
	return dara.Validate(s)
}
