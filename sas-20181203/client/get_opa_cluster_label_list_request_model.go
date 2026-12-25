// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOpaClusterLabelListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *GetOpaClusterLabelListRequest
	GetClusterId() *string
	SetCurrentPage(v int32) *GetOpaClusterLabelListRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *GetOpaClusterLabelListRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *GetOpaClusterLabelListRequest
	GetResourceDirectoryAccountId() *int64
	SetTagName(v string) *GetOpaClusterLabelListRequest
	GetTagName() *string
}

type GetOpaClusterLabelListRequest struct {
	// The ID of the container cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](https://help.aliyun.com/document_detail/182997.html) operation to obtain this parameter.
	//
	// example:
	//
	// c556c8133b5ad4378b7fc533ddbda****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The number of the current page when paging.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries to return on each page when paging. Default value: 200. Maximum value: 200. If this parameter is left empty, 200 entries are returned by default.
	//
	// > Specify a value for the PageSize parameter.
	//
	// example:
	//
	// 20
	PageSize                   *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The tag name.
	//
	// example:
	//
	// test
	TagName *string `json:"TagName,omitempty" xml:"TagName,omitempty"`
}

func (s GetOpaClusterLabelListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOpaClusterLabelListRequest) GoString() string {
	return s.String()
}

func (s *GetOpaClusterLabelListRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *GetOpaClusterLabelListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *GetOpaClusterLabelListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetOpaClusterLabelListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOpaClusterLabelListRequest) GetTagName() *string {
	return s.TagName
}

func (s *GetOpaClusterLabelListRequest) SetClusterId(v string) *GetOpaClusterLabelListRequest {
	s.ClusterId = &v
	return s
}

func (s *GetOpaClusterLabelListRequest) SetCurrentPage(v int32) *GetOpaClusterLabelListRequest {
	s.CurrentPage = &v
	return s
}

func (s *GetOpaClusterLabelListRequest) SetPageSize(v int32) *GetOpaClusterLabelListRequest {
	s.PageSize = &v
	return s
}

func (s *GetOpaClusterLabelListRequest) SetResourceDirectoryAccountId(v int64) *GetOpaClusterLabelListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOpaClusterLabelListRequest) SetTagName(v string) *GetOpaClusterLabelListRequest {
	s.TagName = &v
	return s
}

func (s *GetOpaClusterLabelListRequest) Validate() error {
	return dara.Validate(s)
}
