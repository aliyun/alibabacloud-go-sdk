// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGroupedContainerInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *DescribeGroupedContainerInstancesRequest
	GetCriteria() *string
	SetCurrentPage(v int32) *DescribeGroupedContainerInstancesRequest
	GetCurrentPage() *int32
	SetFieldValue(v string) *DescribeGroupedContainerInstancesRequest
	GetFieldValue() *string
	SetGroupField(v string) *DescribeGroupedContainerInstancesRequest
	GetGroupField() *string
	SetIncludeMulticloud(v bool) *DescribeGroupedContainerInstancesRequest
	GetIncludeMulticloud() *bool
	SetLogicalExp(v string) *DescribeGroupedContainerInstancesRequest
	GetLogicalExp() *string
	SetPageSize(v int32) *DescribeGroupedContainerInstancesRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeGroupedContainerInstancesRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeGroupedContainerInstancesRequest struct {
	// The conditions for searching assets. The value is in JSON format. Separate multiple conditions with commas (,). Example: `[{"name":"riskStatus","value":"YES"},{"name":"riskLevel","value":"2"}]`.
	//
	// > You can search for assets by using conditions such as the instance ID, instance name, VPC ID, region, and public IP address. You can call the [DescribeCriteria](~~DescribeCriteria~~) operation to query the supported search conditions.
	//
	// example:
	//
	// [{"name":"riskStatus","value":"YES"},{"name":"riskLevel","value":"2"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The page number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The search condition for different group types. Specify the search condition based on the value of GroupField:
	//
	// - If **GroupField*	- is set to **pod**, specify the name of the pod to query.
	//
	// - If **GroupField*	- is set to **appName**, specify the name of the application to query.
	//
	// - If **GroupField*	- is set to **namespace**, specify the namespace to query.
	//
	// - If **GroupField*	- is set to **clusterId**, specify the ID of the cluster to query.
	//
	// - If **GroupField*	- is set to **image**, specify the name of the image to query.
	//
	// > Fuzzy search is supported for all the preceding search conditions.
	//
	// example:
	//
	// cas-adad-qeqwe
	FieldValue *string `json:"FieldValue,omitempty" xml:"FieldValue,omitempty"`
	// The group type to query. Valid values:
	//
	// - **pod**: pod.
	//
	// - **appName**: application name.
	//
	// - **namespace**: namespace.
	//
	// - **clusterId**: cluster ID.
	//
	// - **image**: image.
	//
	// This parameter is required.
	//
	// example:
	//
	// pod
	GroupField *string `json:"GroupField,omitempty" xml:"GroupField,omitempty"`
	// Specifies whether to enable the unified multi-cloud directory. This parameter takes effect only when GroupField is set to clusterId. If this parameter is omitted or set to false, the historical query logic is used.
	IncludeMulticloud *bool `json:"IncludeMulticloud,omitempty" xml:"IncludeMulticloud,omitempty"`
	// The logical relationship among multiple search conditions. Valid values:
	//
	// - **OR**: The logical relationship among multiple conditions is **OR**.
	//
	// - **AND**: The logical relationship among multiple conditions is **AND**.
	//
	// example:
	//
	// OR
	LogicalExp *string `json:"LogicalExp,omitempty" xml:"LogicalExp,omitempty"`
	// Settings for paging in a paged query, specifying the number of container assets to return on each page. Default value: **20**, which indicates that 20 container asset entries are displayed on each page.
	//
	// > Do not leave PageSize empty.
	//
	// example:
	//
	// 20
	PageSize                   *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeGroupedContainerInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGroupedContainerInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGroupedContainerInstancesRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *DescribeGroupedContainerInstancesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeGroupedContainerInstancesRequest) GetFieldValue() *string {
	return s.FieldValue
}

func (s *DescribeGroupedContainerInstancesRequest) GetGroupField() *string {
	return s.GroupField
}

func (s *DescribeGroupedContainerInstancesRequest) GetIncludeMulticloud() *bool {
	return s.IncludeMulticloud
}

func (s *DescribeGroupedContainerInstancesRequest) GetLogicalExp() *string {
	return s.LogicalExp
}

func (s *DescribeGroupedContainerInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGroupedContainerInstancesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeGroupedContainerInstancesRequest) SetCriteria(v string) *DescribeGroupedContainerInstancesRequest {
	s.Criteria = &v
	return s
}

func (s *DescribeGroupedContainerInstancesRequest) SetCurrentPage(v int32) *DescribeGroupedContainerInstancesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeGroupedContainerInstancesRequest) SetFieldValue(v string) *DescribeGroupedContainerInstancesRequest {
	s.FieldValue = &v
	return s
}

func (s *DescribeGroupedContainerInstancesRequest) SetGroupField(v string) *DescribeGroupedContainerInstancesRequest {
	s.GroupField = &v
	return s
}

func (s *DescribeGroupedContainerInstancesRequest) SetIncludeMulticloud(v bool) *DescribeGroupedContainerInstancesRequest {
	s.IncludeMulticloud = &v
	return s
}

func (s *DescribeGroupedContainerInstancesRequest) SetLogicalExp(v string) *DescribeGroupedContainerInstancesRequest {
	s.LogicalExp = &v
	return s
}

func (s *DescribeGroupedContainerInstancesRequest) SetPageSize(v int32) *DescribeGroupedContainerInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeGroupedContainerInstancesRequest) SetResourceDirectoryAccountId(v int64) *DescribeGroupedContainerInstancesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeGroupedContainerInstancesRequest) Validate() error {
	return dara.Validate(s)
}
