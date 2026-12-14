// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRestoreJobs2Request interface {
	dara.Model
	String() string
	GoString() string
	SetEdition(v string) *DescribeRestoreJobs2Request
	GetEdition() *string
	SetFilters(v []*DescribeRestoreJobs2RequestFilters) *DescribeRestoreJobs2Request
	GetFilters() []*DescribeRestoreJobs2RequestFilters
	SetPageNumber(v int32) *DescribeRestoreJobs2Request
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeRestoreJobs2Request
	GetPageSize() *int32
	SetRestoreType(v string) *DescribeRestoreJobs2Request
	GetRestoreType() *string
}

type DescribeRestoreJobs2Request struct {
	// The edition type. Valid values: BASIC and STANDARD. Default value: STANDARD.
	//
	// example:
	//
	// STANDARD
	Edition *string `json:"Edition,omitempty" xml:"Edition,omitempty"`
	// The key-value pairs in the query filter.
	Filters []*DescribeRestoreJobs2RequestFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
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
	// The type of the restore job. Valid values:
	//
	//   - **ECS_FILE**: Restores data to ECS files.
	//
	//   - **OSS**: Restores data to Alibaba Cloud OSS.
	//
	//   - **NAS**: Restores data to Alibaba Cloud NAS.
	//
	//   - **COMMON_FILE_SYSTEM**: Restores data to Cloud Paralleled File System (CPFS) by using an agent.
	//
	//   - **OTS_TABLE**: Restores data to Alibaba Cloud Tablestore.
	//
	//   - **UDM_ECS_ROLLBACK**: Restores data to an Alibaba Cloud ECS instance.
	//
	//   - **CPFS**: Restores data to CPFS without using an agent.
	//
	// example:
	//
	// ECS_FILE
	RestoreType *string `json:"RestoreType,omitempty" xml:"RestoreType,omitempty"`
}

func (s DescribeRestoreJobs2Request) String() string {
	return dara.Prettify(s)
}

func (s DescribeRestoreJobs2Request) GoString() string {
	return s.String()
}

func (s *DescribeRestoreJobs2Request) GetEdition() *string {
	return s.Edition
}

func (s *DescribeRestoreJobs2Request) GetFilters() []*DescribeRestoreJobs2RequestFilters {
	return s.Filters
}

func (s *DescribeRestoreJobs2Request) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeRestoreJobs2Request) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeRestoreJobs2Request) GetRestoreType() *string {
	return s.RestoreType
}

func (s *DescribeRestoreJobs2Request) SetEdition(v string) *DescribeRestoreJobs2Request {
	s.Edition = &v
	return s
}

func (s *DescribeRestoreJobs2Request) SetFilters(v []*DescribeRestoreJobs2RequestFilters) *DescribeRestoreJobs2Request {
	s.Filters = v
	return s
}

func (s *DescribeRestoreJobs2Request) SetPageNumber(v int32) *DescribeRestoreJobs2Request {
	s.PageNumber = &v
	return s
}

func (s *DescribeRestoreJobs2Request) SetPageSize(v int32) *DescribeRestoreJobs2Request {
	s.PageSize = &v
	return s
}

func (s *DescribeRestoreJobs2Request) SetRestoreType(v string) *DescribeRestoreJobs2Request {
	s.RestoreType = &v
	return s
}

func (s *DescribeRestoreJobs2Request) Validate() error {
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

type DescribeRestoreJobs2RequestFilters struct {
	// The key in the query filter. Valid values:
	//
	//   - **RegionId**: The region ID.
	//
	//   - **PlanId**: Instance ID of the backup plan.
	//
	//   - **JobId**: Instance ID of the backup job.
	//
	//   - **VaultId**: Instance ID of the backup vault.
	//
	//   - **InstanceId**: Instance ID of the ECS instance.
	//
	//   - **Bucket**: The name of the OSS bucket.
	//
	//   - **FileSystemId**: Instance ID of the file system.
	//
	//   - **Status**: The status of the job.
	//
	//   - **CompleteTime**: The completion time of the job.
	//
	// example:
	//
	// VaultId
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The matching operator. Default value: IN. This parameter specifies the matching operator for the key and value in the filter. Valid values:
	//
	//   - **EQUAL**: Equal to.
	//
	//   - **NOT_EQUAL**: Not equal to.
	//
	//   - **GREATER_THAN**: Greater than.
	//
	//   - **GREATER_THAN_OR_EQUAL**: Greater than or equal to.
	//
	//   - **LESS_THAN**: Less than.
	//
	//   - **LESS_THAN_OR_EQUAL**: Less than or equal to.
	//
	//   - **BETWEEN**: Between. The value is a JSON array in the `[lower bound, upper bound]` format.
	//
	//   - **IN**: In. The value is an array.
	//
	// > When you use **CompleteTime*	- as the key, the IN operator is not supported.
	//
	// example:
	//
	// IN
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The values to match in the query filter.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s DescribeRestoreJobs2RequestFilters) String() string {
	return dara.Prettify(s)
}

func (s DescribeRestoreJobs2RequestFilters) GoString() string {
	return s.String()
}

func (s *DescribeRestoreJobs2RequestFilters) GetKey() *string {
	return s.Key
}

func (s *DescribeRestoreJobs2RequestFilters) GetOperator() *string {
	return s.Operator
}

func (s *DescribeRestoreJobs2RequestFilters) GetValues() []*string {
	return s.Values
}

func (s *DescribeRestoreJobs2RequestFilters) SetKey(v string) *DescribeRestoreJobs2RequestFilters {
	s.Key = &v
	return s
}

func (s *DescribeRestoreJobs2RequestFilters) SetOperator(v string) *DescribeRestoreJobs2RequestFilters {
	s.Operator = &v
	return s
}

func (s *DescribeRestoreJobs2RequestFilters) SetValues(v []*string) *DescribeRestoreJobs2RequestFilters {
	s.Values = v
	return s
}

func (s *DescribeRestoreJobs2RequestFilters) Validate() error {
	return dara.Validate(s)
}
