// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOversizeNonPartitionTableInfosRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeOversizeNonPartitionTableInfosRequest
	GetDBClusterId() *string
	SetEndTime(v string) *DescribeOversizeNonPartitionTableInfosRequest
	GetEndTime() *string
	SetLang(v string) *DescribeOversizeNonPartitionTableInfosRequest
	GetLang() *string
	SetOrder(v string) *DescribeOversizeNonPartitionTableInfosRequest
	GetOrder() *string
	SetOwnerAccount(v string) *DescribeOversizeNonPartitionTableInfosRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DescribeOversizeNonPartitionTableInfosRequest
	GetOwnerId() *int64
	SetPageNumber(v int32) *DescribeOversizeNonPartitionTableInfosRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeOversizeNonPartitionTableInfosRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeOversizeNonPartitionTableInfosRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *DescribeOversizeNonPartitionTableInfosRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DescribeOversizeNonPartitionTableInfosRequest
	GetResourceOwnerId() *int64
	SetStartTime(v string) *DescribeOversizeNonPartitionTableInfosRequest
	GetStartTime() *string
}

type DescribeOversizeNonPartitionTableInfosRequest struct {
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-8vb46cpn2aaxxxxxx
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The end time of the query. The time is in UTC. Format: <i>yyyy-MM-ddTHH:mm:ssZ</i>.
	//
	// example:
	//
	// 2021-05-03T15:01:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The language of the file title for downloaded files and specific error messages. Valid values:
	//
	// - **zh**: Simplified Chinese.
	//
	// - **en**: English.
	//
	// - **ja**: Japanese.
	//
	// - **zh-tw**: Traditional Chinese.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Sorts the query results by a specified field. The value is a JSON string. Example: `[{"Field":"SchemaName","Type":"Desc"}]`. Parameters:
	//
	// - `Field`: the field by which to sort the query results. Valid values:
	//
	//     - `SchemaName`: the name of the database to which the table belongs.
	//
	//     - `RowCount`: the number of rows in the table.
	//
	//     - `IndexSize`: the amount of normal index data.
	//
	//     - `PrimaryKeySize`: the amount of primary key index data.
	//
	//     - `DataSize`: the amount of table record data.
	//
	//     - `LocalDataSize`: the amount of hot data.
	//
	//     - `RemoteDataSize`: the amount of cold data.
	//
	//     - `SpaceRatio`: the storage space usage ratio.
	//
	// - `Type`: the sort order. Valid values:
	//
	//     - `Asc`: ascending order.
	//
	//     - `Desc`: descending order.
	//
	// > If this parameter is not specified, the results are sorted in descending order of the total data size of the target tables by default.
	//
	// example:
	//
	// [{\"Field\":\"SchemaName\",\"Type\":\"Asc\"}]
	Order        *string `json:"Order,omitempty" xml:"Order,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The start time of the query. The time is in UTC. Format: yyyy-MM-ddTHH:mm:ssZ.
	//
	// example:
	//
	// 2022-09-06T03:06:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeOversizeNonPartitionTableInfosRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeOversizeNonPartitionTableInfosRequest) GoString() string {
	return s.String()
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetOrder() *string {
	return s.Order
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetDBClusterId(v string) *DescribeOversizeNonPartitionTableInfosRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetEndTime(v string) *DescribeOversizeNonPartitionTableInfosRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetLang(v string) *DescribeOversizeNonPartitionTableInfosRequest {
	s.Lang = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetOrder(v string) *DescribeOversizeNonPartitionTableInfosRequest {
	s.Order = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetOwnerAccount(v string) *DescribeOversizeNonPartitionTableInfosRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetOwnerId(v int64) *DescribeOversizeNonPartitionTableInfosRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetPageNumber(v int32) *DescribeOversizeNonPartitionTableInfosRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetPageSize(v int32) *DescribeOversizeNonPartitionTableInfosRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetRegionId(v string) *DescribeOversizeNonPartitionTableInfosRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetResourceOwnerAccount(v string) *DescribeOversizeNonPartitionTableInfosRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetResourceOwnerId(v int64) *DescribeOversizeNonPartitionTableInfosRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) SetStartTime(v string) *DescribeOversizeNonPartitionTableInfosRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeOversizeNonPartitionTableInfosRequest) Validate() error {
	return dara.Validate(s)
}
