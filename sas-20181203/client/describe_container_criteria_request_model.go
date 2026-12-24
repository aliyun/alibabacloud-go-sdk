// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeContainerCriteriaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupField(v string) *DescribeContainerCriteriaRequest
	GetGroupField() *string
	SetIncludeMulticloud(v bool) *DescribeContainerCriteriaRequest
	GetIncludeMulticloud() *bool
	SetResourceDirectoryAccountId(v int64) *DescribeContainerCriteriaRequest
	GetResourceDirectoryAccountId() *int64
	SetValue(v string) *DescribeContainerCriteriaRequest
	GetValue() *string
}

type DescribeContainerCriteriaRequest struct {
	// The search field. Valid values:
	//
	// - **pod**: Pod.
	//
	// - **appName**: Application name.
	//
	// - **clusterId**: Cluster ID.
	//
	// - **namespace**: Namespace.
	//
	// - **image**: Image.
	//
	// - **containerScan**: Container scan.
	//
	// example:
	//
	// clusterId
	GroupField *string `json:"GroupField,omitempty" xml:"GroupField,omitempty"`
	// Specifies whether to include connected multi-cloud clusters in the cluster search criteria. If this parameter is set to true, GroupField must be set to clusterId. If this parameter is not specified or is set to false, the original search criteria are used.
	//
	// example:
	//
	// true
	IncludeMulticloud          *bool  `json:"IncludeMulticloud,omitempty" xml:"IncludeMulticloud,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The value of the search field. Fuzzy search is supported for application names, node names, namespaces, cluster names, public IP addresses, pod IP addresses, regions, pods, instance IDs, cluster IDs, and container IDs.
	//
	// example:
	//
	// cfb41a869c71e4678a97021582dd8a****
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeContainerCriteriaRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerCriteriaRequest) GoString() string {
	return s.String()
}

func (s *DescribeContainerCriteriaRequest) GetGroupField() *string {
	return s.GroupField
}

func (s *DescribeContainerCriteriaRequest) GetIncludeMulticloud() *bool {
	return s.IncludeMulticloud
}

func (s *DescribeContainerCriteriaRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeContainerCriteriaRequest) GetValue() *string {
	return s.Value
}

func (s *DescribeContainerCriteriaRequest) SetGroupField(v string) *DescribeContainerCriteriaRequest {
	s.GroupField = &v
	return s
}

func (s *DescribeContainerCriteriaRequest) SetIncludeMulticloud(v bool) *DescribeContainerCriteriaRequest {
	s.IncludeMulticloud = &v
	return s
}

func (s *DescribeContainerCriteriaRequest) SetResourceDirectoryAccountId(v int64) *DescribeContainerCriteriaRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeContainerCriteriaRequest) SetValue(v string) *DescribeContainerCriteriaRequest {
	s.Value = &v
	return s
}

func (s *DescribeContainerCriteriaRequest) Validate() error {
	return dara.Validate(s)
}
