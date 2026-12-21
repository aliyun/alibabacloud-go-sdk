// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeImageListRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeImageListRequest
	GetPageSize() *int32
	SetRepoName(v string) *DescribeImageListRequest
	GetRepoName() *string
	SetRiskStatus(v string) *DescribeImageListRequest
	GetRiskStatus() *string
}

type DescribeImageListRequest struct {
	// The page number of the page to return. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries to return on each page. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The name of the image repository. Exact match filtering is applied. If you do not specify this parameter, no filter is applied.
	//
	// example:
	//
	// opa-test
	RepoName *string `json:"RepoName,omitempty" xml:"RepoName,omitempty"`
	// The risk status of the image for exact match filtering. Valid values:
	//
	// - **YES**: The image has risks.
	//
	// - **NO**: The image has no risks.
	//
	// example:
	//
	// YES
	RiskStatus *string `json:"RiskStatus,omitempty" xml:"RiskStatus,omitempty"`
}

func (s DescribeImageListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageListRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageListRequest) GetRepoName() *string {
	return s.RepoName
}

func (s *DescribeImageListRequest) GetRiskStatus() *string {
	return s.RiskStatus
}

func (s *DescribeImageListRequest) SetCurrentPage(v int32) *DescribeImageListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageListRequest) SetPageSize(v int32) *DescribeImageListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageListRequest) SetRepoName(v string) *DescribeImageListRequest {
	s.RepoName = &v
	return s
}

func (s *DescribeImageListRequest) SetRiskStatus(v string) *DescribeImageListRequest {
	s.RiskStatus = &v
	return s
}

func (s *DescribeImageListRequest) Validate() error {
	return dara.Validate(s)
}
