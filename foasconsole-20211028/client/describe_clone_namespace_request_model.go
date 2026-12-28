// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCloneNamespaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DescribeCloneNamespaceRequest
	GetInstanceId() *string
	SetPageIndex(v int32) *DescribeCloneNamespaceRequest
	GetPageIndex() *int32
	SetPageSize(v int32) *DescribeCloneNamespaceRequest
	GetPageSize() *int32
	SetRegion(v string) *DescribeCloneNamespaceRequest
	GetRegion() *string
}

type DescribeCloneNamespaceRequest struct {
	// The ID of the target workspace for which to query the cloning history.
	//
	// This parameter is required.
	//
	// example:
	//
	// f-cn-wwo36qk****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageIndex *int32 `json:"PageIndex,omitempty" xml:"PageIndex,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID of the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
}

func (s DescribeCloneNamespaceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceRequest) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeCloneNamespaceRequest) GetPageIndex() *int32 {
	return s.PageIndex
}

func (s *DescribeCloneNamespaceRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeCloneNamespaceRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeCloneNamespaceRequest) SetInstanceId(v string) *DescribeCloneNamespaceRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeCloneNamespaceRequest) SetPageIndex(v int32) *DescribeCloneNamespaceRequest {
	s.PageIndex = &v
	return s
}

func (s *DescribeCloneNamespaceRequest) SetPageSize(v int32) *DescribeCloneNamespaceRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeCloneNamespaceRequest) SetRegion(v string) *DescribeCloneNamespaceRequest {
	s.Region = &v
	return s
}

func (s *DescribeCloneNamespaceRequest) Validate() error {
	return dara.Validate(s)
}
