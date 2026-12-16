// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataSourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnvType(v string) *ListDataSourcesRequest
	GetEnvType() *string
	SetName(v string) *ListDataSourcesRequest
	GetName() *string
	SetOrder(v string) *ListDataSourcesRequest
	GetOrder() *string
	SetPageNumber(v int32) *ListDataSourcesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListDataSourcesRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListDataSourcesRequest
	GetProjectId() *int64
	SetSortBy(v string) *ListDataSourcesRequest
	GetSortBy() *string
	SetTags(v string) *ListDataSourcesRequest
	GetTags() *string
	SetTypes(v []*string) *ListDataSourcesRequest
	GetTypes() []*string
}

type ListDataSourcesRequest struct {
	// The environment type of the data source. Valid values:
	//
	// - Dev: development environment.
	//
	// - Prod: production environment.
	//
	// example:
	//
	// Prod
	EnvType *string `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	// The name of the data source. Fuzzy match is supported.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The sort order of the data sources. Valid values:
	//
	// - Desc: descending order.
	//
	// - Asc: ascending order.
	//
	// Default value: Desc.
	//
	// example:
	//
	// Desc
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://workbench.data.aliyun.com/console) and go to the Workspace Management page to obtain the workspace ID.
	//
	// This parameter specifies the DataWorks workspace for the current API call.
	//
	// This parameter is required.
	//
	// example:
	//
	// 17820
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The field by which to sort the data sources. Valid values:
	//
	// - CreateTime: sort by creation time.
	//
	// - Id: sort by data source ID.
	//
	// - Name: sort by data source name.
	//
	// Default value: CreateTime.
	//
	// example:
	//
	// CreateTime
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The tags of the data sources. You can filter data sources by tag.
	//
	// - Multiple values are connected by the AND operator. For example, if you specify `["tag1", "tag2", "tag3"]`, the system queries data sources that have all three tags.
	//
	// - If you do not specify this parameter or leave it empty, no tag filtering is applied. You can specify up to 10 tags.
	//
	// example:
	//
	// ["tag1", "tag2", "tag3"]
	Tags *string `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// The types of the data sources used to filter the query results. You can specify multiple types.
	Types []*string `json:"Types,omitempty" xml:"Types,omitempty" type:"Repeated"`
}

func (s ListDataSourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourcesRequest) GoString() string {
	return s.String()
}

func (s *ListDataSourcesRequest) GetEnvType() *string {
	return s.EnvType
}

func (s *ListDataSourcesRequest) GetName() *string {
	return s.Name
}

func (s *ListDataSourcesRequest) GetOrder() *string {
	return s.Order
}

func (s *ListDataSourcesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListDataSourcesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDataSourcesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListDataSourcesRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListDataSourcesRequest) GetTags() *string {
	return s.Tags
}

func (s *ListDataSourcesRequest) GetTypes() []*string {
	return s.Types
}

func (s *ListDataSourcesRequest) SetEnvType(v string) *ListDataSourcesRequest {
	s.EnvType = &v
	return s
}

func (s *ListDataSourcesRequest) SetName(v string) *ListDataSourcesRequest {
	s.Name = &v
	return s
}

func (s *ListDataSourcesRequest) SetOrder(v string) *ListDataSourcesRequest {
	s.Order = &v
	return s
}

func (s *ListDataSourcesRequest) SetPageNumber(v int32) *ListDataSourcesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListDataSourcesRequest) SetPageSize(v int32) *ListDataSourcesRequest {
	s.PageSize = &v
	return s
}

func (s *ListDataSourcesRequest) SetProjectId(v int64) *ListDataSourcesRequest {
	s.ProjectId = &v
	return s
}

func (s *ListDataSourcesRequest) SetSortBy(v string) *ListDataSourcesRequest {
	s.SortBy = &v
	return s
}

func (s *ListDataSourcesRequest) SetTags(v string) *ListDataSourcesRequest {
	s.Tags = &v
	return s
}

func (s *ListDataSourcesRequest) SetTypes(v []*string) *ListDataSourcesRequest {
	s.Types = v
	return s
}

func (s *ListDataSourcesRequest) Validate() error {
	return dara.Validate(s)
}
