// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeReplicationJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessStatus(v string) *DescribeReplicationJobsRequest
	GetBusinessStatus() *string
	SetInstanceId(v []*string) *DescribeReplicationJobsRequest
	GetInstanceId() []*string
	SetJobId(v []*string) *DescribeReplicationJobsRequest
	GetJobId() []*string
	SetJobType(v int32) *DescribeReplicationJobsRequest
	GetJobType() *int32
	SetName(v string) *DescribeReplicationJobsRequest
	GetName() *string
	SetOwnerId(v int64) *DescribeReplicationJobsRequest
	GetOwnerId() *int64
	SetPageNumber(v int32) *DescribeReplicationJobsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeReplicationJobsRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeReplicationJobsRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeReplicationJobsRequest
	GetResourceGroupId() *string
	SetResourceOwnerAccount(v string) *DescribeReplicationJobsRequest
	GetResourceOwnerAccount() *string
	SetSourceId(v []*string) *DescribeReplicationJobsRequest
	GetSourceId() []*string
	SetStatus(v string) *DescribeReplicationJobsRequest
	GetStatus() *string
	SetTag(v []*DescribeReplicationJobsRequestTag) *DescribeReplicationJobsRequest
	GetTag() []*DescribeReplicationJobsRequestTag
}

type DescribeReplicationJobsRequest struct {
	// The business status of the migration task. Valid values:
	//
	// - Preparing: Preparing.
	//
	// - Syncing: Synchronizing.
	//
	// - Processing: Processing.
	//
	// - Cleaning: Cleaning.
	//
	// example:
	//
	// Preparing
	BusinessStatus *string `json:"BusinessStatus,omitempty" xml:"BusinessStatus,omitempty"`
	// The instance IDs.
	InstanceId []*string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty" type:"Repeated"`
	// The IDs of the migration tasks. Maximum value of N: 50.
	//
	// example:
	//
	// ["j-bp19vlwm0tyigbmj****"]
	JobId []*string `json:"JobId,omitempty" xml:"JobId,omitempty" type:"Repeated"`
	// The type of the migration task. Valid values:
	//
	// - 0: Server migration.
	//
	// - 1: Operating system migration.
	//
	// - 2: Cross-zone migration.
	//
	// - 3: VMware agentless migration.
	//
	// example:
	//
	// 0
	JobType *int32 `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The name of the migration task.
	//
	// example:
	//
	// testMigrationTaskName
	Name    *string `json:"Name,omitempty" xml:"Name,omitempty"`
	OwnerId *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The page number of the migration task list in the returned result. Pages start from 1.
	//
	// Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The paging settings for the number of entries per page in a paged query. Maximum value: 50.
	//
	// Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the destination Alibaba Cloud region to which the migration source is migrated.
	//
	// For example, if you want to migrate a source server to the China (Hangzhou) region, set RegionId to `cn-hangzhou`. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) operation to query the most recent region list.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmw3ty5y7****
	ResourceGroupId      *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The IDs of the migration sources. Maximum value of N: 50.
	//
	// example:
	//
	// ["s-bp1e2fsl57knvuug****"]
	SourceId []*string `json:"SourceId,omitempty" xml:"SourceId,omitempty" type:"Repeated"`
	// The main status of the migration task. Valid values:
	//
	// - Ready: Not started.
	//
	// - Running: Running.
	//
	// - Stopped: Paused.
	//
	// - InError: Error.
	//
	// - Finished: Completed.
	//
	// - Waiting: Waiting.
	//
	// - Expired: Expired.
	//
	// - Deleting: Deleting.
	//
	// example:
	//
	// Ready
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tags that are added to Server Migration Center (SMC) resources.
	Tag []*DescribeReplicationJobsRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsRequest) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsRequest) GetBusinessStatus() *string {
	return s.BusinessStatus
}

func (s *DescribeReplicationJobsRequest) GetInstanceId() []*string {
	return s.InstanceId
}

func (s *DescribeReplicationJobsRequest) GetJobId() []*string {
	return s.JobId
}

func (s *DescribeReplicationJobsRequest) GetJobType() *int32 {
	return s.JobType
}

func (s *DescribeReplicationJobsRequest) GetName() *string {
	return s.Name
}

func (s *DescribeReplicationJobsRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DescribeReplicationJobsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeReplicationJobsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeReplicationJobsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeReplicationJobsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeReplicationJobsRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DescribeReplicationJobsRequest) GetSourceId() []*string {
	return s.SourceId
}

func (s *DescribeReplicationJobsRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeReplicationJobsRequest) GetTag() []*DescribeReplicationJobsRequestTag {
	return s.Tag
}

func (s *DescribeReplicationJobsRequest) SetBusinessStatus(v string) *DescribeReplicationJobsRequest {
	s.BusinessStatus = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetInstanceId(v []*string) *DescribeReplicationJobsRequest {
	s.InstanceId = v
	return s
}

func (s *DescribeReplicationJobsRequest) SetJobId(v []*string) *DescribeReplicationJobsRequest {
	s.JobId = v
	return s
}

func (s *DescribeReplicationJobsRequest) SetJobType(v int32) *DescribeReplicationJobsRequest {
	s.JobType = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetName(v string) *DescribeReplicationJobsRequest {
	s.Name = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetOwnerId(v int64) *DescribeReplicationJobsRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetPageNumber(v int32) *DescribeReplicationJobsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetPageSize(v int32) *DescribeReplicationJobsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetRegionId(v string) *DescribeReplicationJobsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetResourceGroupId(v string) *DescribeReplicationJobsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetResourceOwnerAccount(v string) *DescribeReplicationJobsRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetSourceId(v []*string) *DescribeReplicationJobsRequest {
	s.SourceId = v
	return s
}

func (s *DescribeReplicationJobsRequest) SetStatus(v string) *DescribeReplicationJobsRequest {
	s.Status = &v
	return s
}

func (s *DescribeReplicationJobsRequest) SetTag(v []*DescribeReplicationJobsRequestTag) *DescribeReplicationJobsRequest {
	s.Tag = v
	return s
}

func (s *DescribeReplicationJobsRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsRequestTag struct {
	// The key of the tag that is added to an SMC resource. Valid values of N: 1 to 20.
	//
	// The tag key can be an empty string. The tag key can be up to 64 characters in length and cannot contain http:// or https://.
	//
	// example:
	//
	// TestKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the tag that is added to an SMC resource. Valid values of N: 1 to 20.
	//
	// The tag value can be an empty string. The tag value can be up to 64 characters in length and cannot contain http:// or https://.
	//
	// example:
	//
	// TestValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeReplicationJobsRequestTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsRequestTag) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsRequestTag) GetKey() *string {
	return s.Key
}

func (s *DescribeReplicationJobsRequestTag) GetValue() *string {
	return s.Value
}

func (s *DescribeReplicationJobsRequestTag) SetKey(v string) *DescribeReplicationJobsRequestTag {
	s.Key = &v
	return s
}

func (s *DescribeReplicationJobsRequestTag) SetValue(v string) *DescribeReplicationJobsRequestTag {
	s.Value = &v
	return s
}

func (s *DescribeReplicationJobsRequestTag) Validate() error {
	return dara.Validate(s)
}
