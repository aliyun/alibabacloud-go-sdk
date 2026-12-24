// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupClientsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeBackupClientsRequest
	GetResourceDirectoryAccountId() *int64
	SetSupportRegionId(v string) *DescribeBackupClientsRequest
	GetSupportRegionId() *string
}

type DescribeBackupClientsRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The region supported by the anti-ransomware feature to query. You can call the [DescribeSupportRegion](~~DescribeSupportRegion~~) operation to query the regions supported by the anti-ransomware feature.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	SupportRegionId *string `json:"SupportRegionId,omitempty" xml:"SupportRegionId,omitempty"`
}

func (s DescribeBackupClientsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupClientsRequest) GoString() string {
	return s.String()
}

func (s *DescribeBackupClientsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeBackupClientsRequest) GetSupportRegionId() *string {
	return s.SupportRegionId
}

func (s *DescribeBackupClientsRequest) SetResourceDirectoryAccountId(v int64) *DescribeBackupClientsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeBackupClientsRequest) SetSupportRegionId(v string) *DescribeBackupClientsRequest {
	s.SupportRegionId = &v
	return s
}

func (s *DescribeBackupClientsRequest) Validate() error {
	return dara.Validate(s)
}
