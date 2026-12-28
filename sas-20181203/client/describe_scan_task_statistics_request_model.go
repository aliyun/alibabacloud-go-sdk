// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeScanTaskStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLevels(v string) *DescribeScanTaskStatisticsRequest
	GetLevels() *string
	SetResourceDirectoryAccountId(v int64) *DescribeScanTaskStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeScanTaskStatisticsRequest struct {
	// The urgency levels of the virus detection alert events to query. Separate multiple urgency levels with commas (,). The urgency levels are listed in descending order. Valid values:
	//
	// - **serious**: urgent
	//
	// - **suspicious**: suspicious
	//
	// - **remind**: reminder
	//
	// example:
	//
	// serious,suspicious,remind
	Levels *string `json:"Levels,omitempty" xml:"Levels,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeScanTaskStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeScanTaskStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeScanTaskStatisticsRequest) GetLevels() *string {
	return s.Levels
}

func (s *DescribeScanTaskStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeScanTaskStatisticsRequest) SetLevels(v string) *DescribeScanTaskStatisticsRequest {
	s.Levels = &v
	return s
}

func (s *DescribeScanTaskStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeScanTaskStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeScanTaskStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
