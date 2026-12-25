// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageRepoListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeImageRepoListRequest
	GetCurrentPage() *int32
	SetFieldName(v string) *DescribeImageRepoListRequest
	GetFieldName() *string
	SetFieldValue(v string) *DescribeImageRepoListRequest
	GetFieldValue() *string
	SetOperateType(v string) *DescribeImageRepoListRequest
	GetOperateType() *string
	SetPageSize(v int32) *DescribeImageRepoListRequest
	GetPageSize() *int32
	SetRepoName(v string) *DescribeImageRepoListRequest
	GetRepoName() *string
	SetRepoNamespace(v string) *DescribeImageRepoListRequest
	GetRepoNamespace() *string
	SetResourceDirectoryAccountId(v int64) *DescribeImageRepoListRequest
	GetResourceDirectoryAccountId() *int64
	SetSelected(v int32) *DescribeImageRepoListRequest
	GetSelected() *int32
	SetTargetType(v string) *DescribeImageRepoListRequest
	GetTargetType() *string
	SetType(v string) *DescribeImageRepoListRequest
	GetType() *string
}

type DescribeImageRepoListRequest struct {
	// Specifies the page number of the returned results. Default value: **1**, which indicates the first page.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The search field. Valid values:
	//
	// - **repoName**: image repository name.
	//
	// - **repoNamespace**: image repository namespace.
	//
	// > This parameter takes effect only when **OperateType*	- is set to **other**.
	//
	// example:
	//
	// repoName
	FieldName *string `json:"FieldName,omitempty" xml:"FieldName,omitempty"`
	// The value of the search field.
	//
	// > This parameter takes effect only when **OperateType*	- is set to **other**.
	//
	// example:
	//
	// zeus
	FieldValue *string `json:"FieldValue,omitempty" xml:"FieldValue,omitempty"`
	// The operation type. Valid values:
	//
	// - **count**: statistics.
	//
	// - **other**: other.
	//
	// example:
	//
	// count
	OperateType *string `json:"OperateType,omitempty" xml:"OperateType,omitempty"`
	// Specifies the maximum number of entries to return on each page during paging in a paged query. Default value: 20. If this parameter is left empty, 20 entries are returned by default.
	//
	// > Do not leave PageSize empty.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The name of the image repository.
	//
	// example:
	//
	// script7
	RepoName *string `json:"RepoName,omitempty" xml:"RepoName,omitempty"`
	// The namespace of the container image repository.
	//
	// example:
	//
	// libssh2
	RepoNamespace              *string `json:"RepoNamespace,omitempty" xml:"RepoNamespace,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies whether the item is selected. Valid values:
	//
	// - **0**: not selected.
	//
	// - **1**: selected.
	//
	// example:
	//
	// 1
	Selected *int32 `json:"Selected,omitempty" xml:"Selected,omitempty"`
	// The operation dimension for the defense switch configuration. Valid values:
	//
	// - **image_repo**: image repository ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// image_repo
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	// The type of the defense switch. Valid values:
	//
	// - **image_repo**: image repository defense.
	//
	// This parameter is required.
	//
	// example:
	//
	// image_repo
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeImageRepoListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageRepoListRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageRepoListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageRepoListRequest) GetFieldName() *string {
	return s.FieldName
}

func (s *DescribeImageRepoListRequest) GetFieldValue() *string {
	return s.FieldValue
}

func (s *DescribeImageRepoListRequest) GetOperateType() *string {
	return s.OperateType
}

func (s *DescribeImageRepoListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageRepoListRequest) GetRepoName() *string {
	return s.RepoName
}

func (s *DescribeImageRepoListRequest) GetRepoNamespace() *string {
	return s.RepoNamespace
}

func (s *DescribeImageRepoListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageRepoListRequest) GetSelected() *int32 {
	return s.Selected
}

func (s *DescribeImageRepoListRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *DescribeImageRepoListRequest) GetType() *string {
	return s.Type
}

func (s *DescribeImageRepoListRequest) SetCurrentPage(v int32) *DescribeImageRepoListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetFieldName(v string) *DescribeImageRepoListRequest {
	s.FieldName = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetFieldValue(v string) *DescribeImageRepoListRequest {
	s.FieldValue = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetOperateType(v string) *DescribeImageRepoListRequest {
	s.OperateType = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetPageSize(v int32) *DescribeImageRepoListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetRepoName(v string) *DescribeImageRepoListRequest {
	s.RepoName = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetRepoNamespace(v string) *DescribeImageRepoListRequest {
	s.RepoNamespace = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageRepoListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetSelected(v int32) *DescribeImageRepoListRequest {
	s.Selected = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetTargetType(v string) *DescribeImageRepoListRequest {
	s.TargetType = &v
	return s
}

func (s *DescribeImageRepoListRequest) SetType(v string) *DescribeImageRepoListRequest {
	s.Type = &v
	return s
}

func (s *DescribeImageRepoListRequest) Validate() error {
	return dara.Validate(s)
}
