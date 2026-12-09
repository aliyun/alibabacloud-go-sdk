// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUniBackupStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeUniBackupStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeUniBackupStatisticsRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeUniBackupStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUniBackupStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeUniBackupStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeUniBackupStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeUniBackupStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeUniBackupStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
