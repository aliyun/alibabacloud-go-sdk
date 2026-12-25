// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStorageBundlesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackendBucketRegionId(v string) *DescribeStorageBundlesRequest
	GetBackendBucketRegionId() *string
	SetPageNumber(v int32) *DescribeStorageBundlesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeStorageBundlesRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *DescribeStorageBundlesRequest
	GetSecurityToken() *string
}

type DescribeStorageBundlesRequest struct {
	// The region where the gateway cluster resides. You can call the DescribeRegions operation to obtain a valid region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BackendBucketRegionId *string `json:"BackendBucketRegionId,omitempty" xml:"BackendBucketRegionId,omitempty"`
	// The page number of the gateway cluster list.
	//
	// Start value: 1.
	//
	// Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page for a paged query.
	//
	// Maximum value: 50.
	//
	// Default value: 10.
	//
	// example:
	//
	// 10
	PageSize      *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeStorageBundlesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeStorageBundlesRequest) GoString() string {
	return s.String()
}

func (s *DescribeStorageBundlesRequest) GetBackendBucketRegionId() *string {
	return s.BackendBucketRegionId
}

func (s *DescribeStorageBundlesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeStorageBundlesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeStorageBundlesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeStorageBundlesRequest) SetBackendBucketRegionId(v string) *DescribeStorageBundlesRequest {
	s.BackendBucketRegionId = &v
	return s
}

func (s *DescribeStorageBundlesRequest) SetPageNumber(v int32) *DescribeStorageBundlesRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeStorageBundlesRequest) SetPageSize(v int32) *DescribeStorageBundlesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeStorageBundlesRequest) SetSecurityToken(v string) *DescribeStorageBundlesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeStorageBundlesRequest) Validate() error {
	return dara.Validate(s)
}
