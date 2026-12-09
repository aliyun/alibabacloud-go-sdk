// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSuspiciousSecurityEventyStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeSuspiciousSecurityEventyStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeSuspiciousSecurityEventyStatisticsRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeSuspiciousSecurityEventyStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSuspiciousSecurityEventyStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSuspiciousSecurityEventyStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSuspiciousSecurityEventyStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeSuspiciousSecurityEventyStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSuspiciousSecurityEventyStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
