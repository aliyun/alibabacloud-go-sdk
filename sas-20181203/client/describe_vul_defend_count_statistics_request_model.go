// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulDefendCountStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeVulDefendCountStatisticsRequest
	GetResourceDirectoryAccountId() *int64
	SetVulType(v string) *DescribeVulDefendCountStatisticsRequest
	GetVulType() *string
}

type DescribeVulDefendCountStatisticsRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of the vulnerability to query. Valid values:
	//
	// - app: application vulnerability
	//
	// - emg: emergency vulnerability
	//
	// example:
	//
	// emg
	VulType *string `json:"VulType,omitempty" xml:"VulType,omitempty"`
}

func (s DescribeVulDefendCountStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulDefendCountStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulDefendCountStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVulDefendCountStatisticsRequest) GetVulType() *string {
	return s.VulType
}

func (s *DescribeVulDefendCountStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeVulDefendCountStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVulDefendCountStatisticsRequest) SetVulType(v string) *DescribeVulDefendCountStatisticsRequest {
	s.VulType = &v
	return s
}

func (s *DescribeVulDefendCountStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
