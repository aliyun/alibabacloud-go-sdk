// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackPathEventStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetAttackPathEventStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAttackPathEventStatisticsRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAttackPathEventStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAttackPathEventStatisticsRequest) GoString() string {
	return s.String()
}

func (s *GetAttackPathEventStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAttackPathEventStatisticsRequest) SetResourceDirectoryAccountId(v int64) *GetAttackPathEventStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAttackPathEventStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
