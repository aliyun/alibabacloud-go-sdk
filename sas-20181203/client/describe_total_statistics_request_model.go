// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTotalStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *DescribeTotalStatisticsRequest
	GetFrom() *string
	SetGroupId(v int64) *DescribeTotalStatisticsRequest
	GetGroupId() *int64
	SetRemark(v string) *DescribeTotalStatisticsRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *DescribeTotalStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeTotalStatisticsRequest struct {
	// The request source of the data. Default value: **aqs**. Valid values:
	//
	// - **sas**: The data request source is Security Center.
	//
	// - **aqs**: The data request source is Server Guard.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The ID of the asset group to query.
	//
	// > You can call the [DescribeAllGroups](https://help.aliyun.com/document_detail/130972.html) operation to obtain this parameter.
	//
	// example:
	//
	// 8076980
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The asset name or public IP address.
	//
	// example:
	//
	// 222.185.XX.XX
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeTotalStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTotalStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeTotalStatisticsRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeTotalStatisticsRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *DescribeTotalStatisticsRequest) GetRemark() *string {
	return s.Remark
}

func (s *DescribeTotalStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeTotalStatisticsRequest) SetFrom(v string) *DescribeTotalStatisticsRequest {
	s.From = &v
	return s
}

func (s *DescribeTotalStatisticsRequest) SetGroupId(v int64) *DescribeTotalStatisticsRequest {
	s.GroupId = &v
	return s
}

func (s *DescribeTotalStatisticsRequest) SetRemark(v string) *DescribeTotalStatisticsRequest {
	s.Remark = &v
	return s
}

func (s *DescribeTotalStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeTotalStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeTotalStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
