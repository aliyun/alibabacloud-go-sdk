// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVirusScanLatestTaskStatisticRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetVirusScanLatestTaskStatisticRequest
	GetResourceDirectoryAccountId() *int64
}

type GetVirusScanLatestTaskStatisticRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetVirusScanLatestTaskStatisticRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVirusScanLatestTaskStatisticRequest) GoString() string {
	return s.String()
}

func (s *GetVirusScanLatestTaskStatisticRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetVirusScanLatestTaskStatisticRequest) SetResourceDirectoryAccountId(v int64) *GetVirusScanLatestTaskStatisticRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetVirusScanLatestTaskStatisticRequest) Validate() error {
	return dara.Validate(s)
}
