// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeHoneyPotSuspStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *DescribeHoneyPotSuspStatisticsRequest
	GetFrom() *string
	SetLang(v string) *DescribeHoneyPotSuspStatisticsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeHoneyPotSuspStatisticsRequest
	GetResourceDirectoryAccountId() *int64
	SetStatisticsDays(v int32) *DescribeHoneyPotSuspStatisticsRequest
	GetStatisticsDays() *int32
	SetStatisticsKeyType(v string) *DescribeHoneyPotSuspStatisticsRequest
	GetStatisticsKeyType() *string
}

type DescribeHoneyPotSuspStatisticsRequest struct {
	// Specifies the source of the request. Set the value to **honeypot**.
	//
	// This parameter is required.
	//
	// example:
	//
	// honeypot
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member account in the resource directory. The member account is an Alibaba Cloud account.
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the time range of the data to query. Unit: days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30
	StatisticsDays *int32 `json:"StatisticsDays,omitempty" xml:"StatisticsDays,omitempty"`
	// Specifies the asset type to query. Valid values:
	//
	// - **vpcInstanceId**: VPC-connected instance
	//
	// - **uuid**: server
	//
	// This parameter is required.
	//
	// example:
	//
	// vpcInstanceId
	StatisticsKeyType *string `json:"StatisticsKeyType,omitempty" xml:"StatisticsKeyType,omitempty"`
}

func (s DescribeHoneyPotSuspStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeHoneyPotSuspStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeHoneyPotSuspStatisticsRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeHoneyPotSuspStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeHoneyPotSuspStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeHoneyPotSuspStatisticsRequest) GetStatisticsDays() *int32 {
	return s.StatisticsDays
}

func (s *DescribeHoneyPotSuspStatisticsRequest) GetStatisticsKeyType() *string {
	return s.StatisticsKeyType
}

func (s *DescribeHoneyPotSuspStatisticsRequest) SetFrom(v string) *DescribeHoneyPotSuspStatisticsRequest {
	s.From = &v
	return s
}

func (s *DescribeHoneyPotSuspStatisticsRequest) SetLang(v string) *DescribeHoneyPotSuspStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeHoneyPotSuspStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeHoneyPotSuspStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeHoneyPotSuspStatisticsRequest) SetStatisticsDays(v int32) *DescribeHoneyPotSuspStatisticsRequest {
	s.StatisticsDays = &v
	return s
}

func (s *DescribeHoneyPotSuspStatisticsRequest) SetStatisticsKeyType(v string) *DescribeHoneyPotSuspStatisticsRequest {
	s.StatisticsKeyType = &v
	return s
}

func (s *DescribeHoneyPotSuspStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
