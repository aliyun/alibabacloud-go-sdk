// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryPartitionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int64) *ListDisasterRecoveryPartitionsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListDisasterRecoveryPartitionsRequest
	GetPageSize() *int64
	SetPartitionName(v string) *ListDisasterRecoveryPartitionsRequest
	GetPartitionName() *string
	SetRegion(v string) *ListDisasterRecoveryPartitionsRequest
	GetRegion() *string
	SetSchemaName(v string) *ListDisasterRecoveryPartitionsRequest
	GetSchemaName() *string
}

type ListDisasterRecoveryPartitionsRequest struct {
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The maximum number of partitions to return per page. Default value: 10. The value must be greater than 0. If the value exceeds 50, 50 is used.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The full partition name for exact filtering. To query all matching partitions under the table, omit this parameter.
	//
	// example:
	//
	// ds=20250101
	PartitionName *string `json:"partitionName,omitempty" xml:"partitionName,omitempty"`
	// The region ID. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The schema name for exact filtering. To query all matching schemas, omit this parameter.
	//
	// example:
	//
	// default
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
}

func (s ListDisasterRecoveryPartitionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryPartitionsRequest) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryPartitionsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDisasterRecoveryPartitionsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDisasterRecoveryPartitionsRequest) GetPartitionName() *string {
	return s.PartitionName
}

func (s *ListDisasterRecoveryPartitionsRequest) GetRegion() *string {
	return s.Region
}

func (s *ListDisasterRecoveryPartitionsRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ListDisasterRecoveryPartitionsRequest) SetPageNumber(v int64) *ListDisasterRecoveryPartitionsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsRequest) SetPageSize(v int64) *ListDisasterRecoveryPartitionsRequest {
	s.PageSize = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsRequest) SetPartitionName(v string) *ListDisasterRecoveryPartitionsRequest {
	s.PartitionName = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsRequest) SetRegion(v string) *ListDisasterRecoveryPartitionsRequest {
	s.Region = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsRequest) SetSchemaName(v string) *ListDisasterRecoveryPartitionsRequest {
	s.SchemaName = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsRequest) Validate() error {
	return dara.Validate(s)
}
