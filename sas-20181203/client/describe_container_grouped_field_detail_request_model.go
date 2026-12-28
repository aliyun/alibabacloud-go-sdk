// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeContainerGroupedFieldDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *DescribeContainerGroupedFieldDetailRequest
	GetCriteria() *string
	SetGroupField(v string) *DescribeContainerGroupedFieldDetailRequest
	GetGroupField() *string
	SetResourceDirectoryAccountId(v int64) *DescribeContainerGroupedFieldDetailRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeContainerGroupedFieldDetailRequest struct {
	// Specifies the conditions for searching assets. This parameter is in JSON format. Separate multiple conditions with commas (,). Example: `[{"name":"riskStatus","value":"YES"},{"name":"riskLevel","value":"2"}]`.
	//
	// > You can search for assets by using conditions such as the instance ID, instance name, VPC ID, region, and public IP address. You can call the [DescribeCriteria](~~DescribeCriteria~~) operation to query the supported search conditions.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{\"name\":\"clusterId\",\"value\":\"cfd26658431084c73a48dd97328ba8acf\"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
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
	// This parameter is required.
	//
	// example:
	//
	// pod
	GroupField *string `json:"GroupField,omitempty" xml:"GroupField,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeContainerGroupedFieldDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerGroupedFieldDetailRequest) GoString() string {
	return s.String()
}

func (s *DescribeContainerGroupedFieldDetailRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *DescribeContainerGroupedFieldDetailRequest) GetGroupField() *string {
	return s.GroupField
}

func (s *DescribeContainerGroupedFieldDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeContainerGroupedFieldDetailRequest) SetCriteria(v string) *DescribeContainerGroupedFieldDetailRequest {
	s.Criteria = &v
	return s
}

func (s *DescribeContainerGroupedFieldDetailRequest) SetGroupField(v string) *DescribeContainerGroupedFieldDetailRequest {
	s.GroupField = &v
	return s
}

func (s *DescribeContainerGroupedFieldDetailRequest) SetResourceDirectoryAccountId(v int64) *DescribeContainerGroupedFieldDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeContainerGroupedFieldDetailRequest) Validate() error {
	return dara.Validate(s)
}
