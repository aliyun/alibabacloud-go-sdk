// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeContainerInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *DescribeContainerInstancesRequest
	GetCriteria() *string
	SetCurrentPage(v int32) *DescribeContainerInstancesRequest
	GetCurrentPage() *int32
	SetLogicalExp(v string) *DescribeContainerInstancesRequest
	GetLogicalExp() *string
	SetPageSize(v int32) *DescribeContainerInstancesRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeContainerInstancesRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeContainerInstancesRequest struct {
	// Specifies the conditions for searching for assets. This parameter is in JSON format. Pay attention to the case sensitivity when you specify this parameter. The parameter includes the following fields:
	//
	// - **name**: the search item.
	//
	// - **value**: the value of the search item.
	//
	// - **logicalExp**: the logical relationship between multiple search items. Valid values:
	//
	//     - **OR**: specifies an OR relationship between multiple conditions.
	//
	//     - **AND**: specifies an AND relationship between multiple conditions.
	//
	// > You can search for assets by using conditions such as container ID, cluster ID, cluster name, cluster type, risk level, and region. You can call the [DescribeContainerCriteria](~~DescribeContainerCriteria~~) operation to query the supported search conditions.
	//
	// example:
	//
	// [{"name":"flag","value":"0|8","logicalExp":"AND"},{"name":"ecsType","value":"!8","logicalExp":"AND"}][{"name":"clusterType","value":"NotManagedKubernetes","logicalExp":"AND"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// Specifies the page number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the logical relationship between multiple search conditions. Valid values:
	//
	// - **OR**: specifies an OR relationship between multiple conditions.
	//
	// - **AND**: specifies an AND relationship between multiple conditions.
	//
	// example:
	//
	// AND
	LogicalExp *string `json:"LogicalExp,omitempty" xml:"LogicalExp,omitempty"`
	// Specifies the maximum number of entries to return on each page in a paging query. Default value: 20. If this parameter is left empty, 20 entries are returned by default.
	//
	// > Specify a value for this parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeContainerInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeContainerInstancesRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *DescribeContainerInstancesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeContainerInstancesRequest) GetLogicalExp() *string {
	return s.LogicalExp
}

func (s *DescribeContainerInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeContainerInstancesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeContainerInstancesRequest) SetCriteria(v string) *DescribeContainerInstancesRequest {
	s.Criteria = &v
	return s
}

func (s *DescribeContainerInstancesRequest) SetCurrentPage(v int32) *DescribeContainerInstancesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeContainerInstancesRequest) SetLogicalExp(v string) *DescribeContainerInstancesRequest {
	s.LogicalExp = &v
	return s
}

func (s *DescribeContainerInstancesRequest) SetPageSize(v int32) *DescribeContainerInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeContainerInstancesRequest) SetResourceDirectoryAccountId(v int64) *DescribeContainerInstancesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeContainerInstancesRequest) Validate() error {
	return dara.Validate(s)
}
