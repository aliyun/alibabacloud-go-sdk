// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOpaClusterImageListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *GetOpaClusterImageListRequest
	GetClusterId() *string
	SetCurrentPage(v int32) *GetOpaClusterImageListRequest
	GetCurrentPage() *int32
	SetImageName(v string) *GetOpaClusterImageListRequest
	GetImageName() *string
	SetPageSize(v int32) *GetOpaClusterImageListRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *GetOpaClusterImageListRequest
	GetResourceDirectoryAccountId() *int64
}

type GetOpaClusterImageListRequest struct {
	// The ID of the container cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// example:
	//
	// c4af4fdf38a98496a9b63c2be5dae****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The page number of the current page during paging for a paged query. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The image name.
	//
	// example:
	//
	// testImage
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The maximum number of entries to return on each page during paging for a paged query. Default value: **20**.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetOpaClusterImageListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOpaClusterImageListRequest) GoString() string {
	return s.String()
}

func (s *GetOpaClusterImageListRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *GetOpaClusterImageListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *GetOpaClusterImageListRequest) GetImageName() *string {
	return s.ImageName
}

func (s *GetOpaClusterImageListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetOpaClusterImageListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOpaClusterImageListRequest) SetClusterId(v string) *GetOpaClusterImageListRequest {
	s.ClusterId = &v
	return s
}

func (s *GetOpaClusterImageListRequest) SetCurrentPage(v int32) *GetOpaClusterImageListRequest {
	s.CurrentPage = &v
	return s
}

func (s *GetOpaClusterImageListRequest) SetImageName(v string) *GetOpaClusterImageListRequest {
	s.ImageName = &v
	return s
}

func (s *GetOpaClusterImageListRequest) SetPageSize(v int32) *GetOpaClusterImageListRequest {
	s.PageSize = &v
	return s
}

func (s *GetOpaClusterImageListRequest) SetResourceDirectoryAccountId(v int64) *GetOpaClusterImageListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOpaClusterImageListRequest) Validate() error {
	return dara.Validate(s)
}
