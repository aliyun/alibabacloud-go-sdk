// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupJobs2Request interface {
	dara.Model
	String() string
	GoString() string
	SetEdition(v string) *DescribeBackupJobs2Request
	GetEdition() *string
	SetFilters(v []*DescribeBackupJobs2RequestFilters) *DescribeBackupJobs2Request
	GetFilters() []*DescribeBackupJobs2RequestFilters
	SetPageNumber(v int32) *DescribeBackupJobs2Request
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeBackupJobs2Request
	GetPageSize() *int32
	SetSortDirection(v string) *DescribeBackupJobs2Request
	GetSortDirection() *string
	SetSourceType(v string) *DescribeBackupJobs2Request
	GetSourceType() *string
}

type DescribeBackupJobs2Request struct {
	// The edition type. Valid values: BASIC and STANDARD. Default value: STANDARD.
	//
	// example:
	//
	// STANDARD
	Edition *string `json:"Edition,omitempty" xml:"Edition,omitempty"`
	// The key-value pairs in the query filter.
	Filters []*DescribeBackupJobs2RequestFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Minimum value: 1. Maximum value: 99. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sort direction. Valid values:
	//
	// - **ASCEND**: Ascending order.
	//
	// - **DESCEND**: Descending order. This is the default value.
	//
	// example:
	//
	// DESCEND
	SortDirection *string `json:"SortDirection,omitempty" xml:"SortDirection,omitempty"`
	// The data source type. Valid values:
	//
	// - **ECS_FILE**: ECS File Backup.
	//
	// - **OSS**: Alibaba Cloud OSS.
	//
	// - **NAS**: Alibaba Cloud NAS.
	//
	// - **OTS**: Alibaba Cloud OTS.
	//
	// - **UDM_ECS**: ECS instances.
	//
	// - **UDM_ECS_DISK**: Cloud disk backup sub-nodes for ECS instance backups.
	//
	// - **COMMON_NAS**: General NAS data sources, including archive NAS data sources and on-premises NAS data sources. You must use the Values parameter of Filters to specify the data source type.
	//
	// - **File**: On-premises File Backup.
	//
	// - **SYNC**: Data synchronization.
	//
	// - **COMMON_FILE_SYSTEM**: CPFS backup with agents.
	//
	// - **CPFS**: Agentless CPFS backup.
	//
	// example:
	//
	// ECS_FILE
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
}

func (s DescribeBackupJobs2Request) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupJobs2Request) GoString() string {
	return s.String()
}

func (s *DescribeBackupJobs2Request) GetEdition() *string {
	return s.Edition
}

func (s *DescribeBackupJobs2Request) GetFilters() []*DescribeBackupJobs2RequestFilters {
	return s.Filters
}

func (s *DescribeBackupJobs2Request) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeBackupJobs2Request) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeBackupJobs2Request) GetSortDirection() *string {
	return s.SortDirection
}

func (s *DescribeBackupJobs2Request) GetSourceType() *string {
	return s.SourceType
}

func (s *DescribeBackupJobs2Request) SetEdition(v string) *DescribeBackupJobs2Request {
	s.Edition = &v
	return s
}

func (s *DescribeBackupJobs2Request) SetFilters(v []*DescribeBackupJobs2RequestFilters) *DescribeBackupJobs2Request {
	s.Filters = v
	return s
}

func (s *DescribeBackupJobs2Request) SetPageNumber(v int32) *DescribeBackupJobs2Request {
	s.PageNumber = &v
	return s
}

func (s *DescribeBackupJobs2Request) SetPageSize(v int32) *DescribeBackupJobs2Request {
	s.PageSize = &v
	return s
}

func (s *DescribeBackupJobs2Request) SetSortDirection(v string) *DescribeBackupJobs2Request {
	s.SortDirection = &v
	return s
}

func (s *DescribeBackupJobs2Request) SetSourceType(v string) *DescribeBackupJobs2Request {
	s.SourceType = &v
	return s
}

func (s *DescribeBackupJobs2Request) Validate() error {
	if s.Filters != nil {
		for _, item := range s.Filters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeBackupJobs2RequestFilters struct {
	// The key in the query filter. Valid values:
	//
	// - **RegionId**: The region ID.
	//
	// - **PlanId**: The backup plan ID.
	//
	// - **JobId**: The backup job ID.
	//
	// - **VaultId**: The vault ID.
	//
	// - **InstanceId**: The ECS instance ID.
	//
	// - **Bucket**: The OSS bucket name.
	//
	// - **FileSystemId**: The file system ID.
	//
	// - **Status**: The job status.
	//
	// - **CreatedTime**: The start time of the job.
	//
	// - **CompleteTime**: The end time of the job.
	//
	// - **InstanceName**: The Tablestore instance name.
	//
	// - **BackupType**: The backup job type. This parameter is required only when SourceType is set to COMMON_NAS.
	//
	// - **ParentId**: The ID of the parent job. This parameter is required when you query subtasks. For example, when SourceType is set to UDM_ECS_DISK, you must specify the ID of a UDM_ECS job.
	//
	// example:
	//
	// VaultId
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The matching mode. Default value: IN. This parameter specifies the matching operator for the key and value in the filter. Valid values:
	//
	// - **EQUAL**: Equal to.
	//
	// - **NOT_EQUAL**: Not equal to.
	//
	// - **GREATER_THAN**: Greater than.
	//
	// - **GREATER_THAN_OR_EQUAL**: Greater than or equal to.
	//
	// - **LESS_THAN**: Less than.
	//
	// - **LESS_THAN_OR_EQUAL**: Less than or equal to.
	//
	// - **BETWEEN**: Between. The value is a JSON array in the `[lower bound, upper bound]` format.
	//
	// - **IN**: In. The value is an array.
	//
	// > When you use **CompleteTime*	- as the key, the IN operator is not supported.
	//
	// example:
	//
	// IN
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The values of the query filter.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s DescribeBackupJobs2RequestFilters) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupJobs2RequestFilters) GoString() string {
	return s.String()
}

func (s *DescribeBackupJobs2RequestFilters) GetKey() *string {
	return s.Key
}

func (s *DescribeBackupJobs2RequestFilters) GetOperator() *string {
	return s.Operator
}

func (s *DescribeBackupJobs2RequestFilters) GetValues() []*string {
	return s.Values
}

func (s *DescribeBackupJobs2RequestFilters) SetKey(v string) *DescribeBackupJobs2RequestFilters {
	s.Key = &v
	return s
}

func (s *DescribeBackupJobs2RequestFilters) SetOperator(v string) *DescribeBackupJobs2RequestFilters {
	s.Operator = &v
	return s
}

func (s *DescribeBackupJobs2RequestFilters) SetValues(v []*string) *DescribeBackupJobs2RequestFilters {
	s.Values = v
	return s
}

func (s *DescribeBackupJobs2RequestFilters) Validate() error {
	return dara.Validate(s)
}
