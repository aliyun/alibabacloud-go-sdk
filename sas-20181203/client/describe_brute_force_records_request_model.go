// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBruteForceRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBlockIp(v string) *DescribeBruteForceRecordsRequest
	GetBlockIp() *string
	SetCurrentPage(v int32) *DescribeBruteForceRecordsRequest
	GetCurrentPage() *int32
	SetInstanceId(v string) *DescribeBruteForceRecordsRequest
	GetInstanceId() *string
	SetPageSize(v int32) *DescribeBruteForceRecordsRequest
	GetPageSize() *int32
	SetRemark(v string) *DescribeBruteForceRecordsRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *DescribeBruteForceRecordsRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DescribeBruteForceRecordsRequest
	GetResourceOwnerId() *int64
	SetStatus(v int32) *DescribeBruteForceRecordsRequest
	GetStatus() *int32
}

type DescribeBruteForceRecordsRequest struct {
	// The IP address blocked by the prevention policy for brute-force attacks.
	//
	// example:
	//
	// 175.106.XX.XX
	BlockIp *string `json:"BlockIp,omitempty" xml:"BlockIp,omitempty"`
	// The page number of the current page for paging in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The instance ID of the server to query.
	//
	// example:
	//
	// i-bp1fu4aqltf1huhc****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of entries to return on each page for paging in a paged query. Default value: 20. If this parameter is left empty, 20 entries are returned by default. Specify this parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The name or IP address of the server to query.
	//
	// example:
	//
	// 222.185.XX.XX
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The status of the defense rule against brute-force attacks. Valid values:
	//
	// - **0**: Invalid.
	//
	// - **1**: Enabled.
	//
	// - **2**: Failed.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeBruteForceRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBruteForceRecordsRequest) GoString() string {
	return s.String()
}

func (s *DescribeBruteForceRecordsRequest) GetBlockIp() *string {
	return s.BlockIp
}

func (s *DescribeBruteForceRecordsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeBruteForceRecordsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeBruteForceRecordsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeBruteForceRecordsRequest) GetRemark() *string {
	return s.Remark
}

func (s *DescribeBruteForceRecordsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeBruteForceRecordsRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeBruteForceRecordsRequest) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeBruteForceRecordsRequest) SetBlockIp(v string) *DescribeBruteForceRecordsRequest {
	s.BlockIp = &v
	return s
}

func (s *DescribeBruteForceRecordsRequest) SetCurrentPage(v int32) *DescribeBruteForceRecordsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeBruteForceRecordsRequest) SetInstanceId(v string) *DescribeBruteForceRecordsRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeBruteForceRecordsRequest) SetPageSize(v int32) *DescribeBruteForceRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeBruteForceRecordsRequest) SetRemark(v string) *DescribeBruteForceRecordsRequest {
	s.Remark = &v
	return s
}

func (s *DescribeBruteForceRecordsRequest) SetResourceDirectoryAccountId(v int64) *DescribeBruteForceRecordsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeBruteForceRecordsRequest) SetResourceOwnerId(v int64) *DescribeBruteForceRecordsRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeBruteForceRecordsRequest) SetStatus(v int32) *DescribeBruteForceRecordsRequest {
	s.Status = &v
	return s
}

func (s *DescribeBruteForceRecordsRequest) Validate() error {
	return dara.Validate(s)
}
