// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDoctorHiveTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *ListDoctorHiveTablesRequest
	GetClusterId() *string
	SetDateTime(v string) *ListDoctorHiveTablesRequest
	GetDateTime() *string
	SetMaxResults(v int32) *ListDoctorHiveTablesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListDoctorHiveTablesRequest
	GetNextToken() *string
	SetOrderBy(v string) *ListDoctorHiveTablesRequest
	GetOrderBy() *string
	SetOrderType(v string) *ListDoctorHiveTablesRequest
	GetOrderType() *string
	SetRegionId(v string) *ListDoctorHiveTablesRequest
	GetRegionId() *string
	SetTableNames(v []*string) *ListDoctorHiveTablesRequest
	GetTableNames() []*string
}

type ListDoctorHiveTablesRequest struct {
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// c-b933c5aac8fe****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The date and time in ISO 8601 format. Example: 2023-01-01 represents January 1, 2023.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-01-01
	DateTime *string `json:"DateTime,omitempty" xml:"DateTime,omitempty"`
	// The maximum number of records to return in a single request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token that specifies the starting position for the next query.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C89568980
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sort criterion. Valid values:
	//
	// - partitionNum: the number of partitions.
	//
	// - totalFileCount: the total number of files.
	//
	// - largeFileCount: the number of large files. A large file is larger than 1 GB in size.
	//
	// - mediumFileCount: the number of medium files. A medium file is 128 MB to 1 GB in size.
	//
	// - smallFileCount: the number of small files. A small file is 10 MB to 128 MB in size.
	//
	// - tinyFileCount: the number of tiny files. A tiny file is larger than 0 MB and smaller than 10 MB in size.
	//
	// - emptyFileCount: the number of empty files. An empty file is 0 MB in size.
	//
	// - largeFileRatio: the proportion of large files. A large file is larger than 1 GB in size.
	//
	// - mediumFileRatio: the proportion of medium files. A medium file is 128 MB to 1 GB in size.
	//
	// - smallFileRatio: the proportion of small files. A small file is 10 MB to 128 MB in size.
	//
	// - tinyFileRatio: the proportion of tiny files. A tiny file is larger than 0 MB and smaller than 10 MB in size.
	//
	// - emptyFileRatio: the proportion of empty files. An empty file is 0 MB in size.
	//
	// - hotDataSize: the size of hot data. Hot data refers to data accessed within the last 7 days.
	//
	// - warmDataSize: the size of warm data. Warm data refers to data not accessed within the last 7 days but accessed within the last 30 days.
	//
	// - coldDataSize: the size of cold data. Cold data refers to data not accessed within the last 30 days but accessed within the last 90 days.
	//
	// - freezeDataSize: the size of frozen data. Frozen data refers to data not accessed within the last 90 days.
	//
	// - totalDataSize: the total data size.
	//
	// - hotDataRatio: the proportion of hot data. Hot data refers to data accessed within the last 7 days.
	//
	// - warmDataRatio: the proportion of warm data. Warm data refers to data not accessed within the last 7 days but accessed within the last 30 days.
	//
	// - coldDataRatio: the proportion of cold data. Cold data refers to data not accessed within the last 30 days but accessed within the last 90 days.
	//
	// - freezeDataRatio: the proportion of frozen data. Frozen data refers to data not accessed within the last 90 days.
	//
	// - totalFileDayGrowthCount: the daily increment of the total number of files.
	//
	// - largeFileDayGrowthCount: the daily increment of the number of large files. A large file is larger than 1 GB in size.
	//
	// - mediumFileDayGrowthCount: the daily increment of the number of medium files. A medium file is 128 MB to 1 GB in size.
	//
	// - smallFileDayGrowthCount: the daily increment of the number of small files. A small file is 10 MB to 128 MB in size.
	//
	// - tinyFileDayGrowthCount: the daily increment of the number of tiny files. A tiny file is larger than 0 MB and smaller than 10 MB in size.
	//
	// - emptyFileDayGrowthCount: the daily increment of the number of empty files. An empty file is 0 MB in size.
	//
	// - hotDataDayGrowthSize: the daily increment of the hot data size. Hot data refers to data accessed within the last 7 days.
	//
	// - warmDataDayGrowthSize: the daily increment of the warm data size. Warm data refers to data not accessed within the last 7 days but accessed within the last 30 days.
	//
	// - coldDataDayGrowthSize: the daily increment of the cold data size. Cold data refers to data not accessed within the last 30 days but accessed within the last 90 days.
	//
	// - freezeDataDayGrowthSize: the daily increment of the frozen data size. Frozen data refers to data not accessed within the last 90 days.
	//
	// - totalDataDayGrowthSize: the daily increment of the total data size.
	//
	// - totalFileCountDayGrowthRatio: the day-over-day growth rate of the total number of files.
	//
	// - largeFileCountDayGrowthRatio: the day-over-day growth rate of the number of large files. A large file is larger than 1 GB in size.
	//
	// - mediumFileCountDayGrowthRatio: the day-over-day growth rate of the number of medium files. A medium file is 128 MB to 1 GB in size.
	//
	// - smallFileCountDayGrowthRatio: the day-over-day growth rate of the number of small files. A small file is 10 MB to 128 MB in size.
	//
	// - tinyFileCountDayGrowthRatio: the day-over-day growth rate of the number of tiny files. A tiny file is larger than 0 MB and smaller than 10 MB in size.
	//
	// - emptyFileCountDayGrowthRatio: the day-over-day growth rate of the number of empty files. An empty file is 0 MB in size.
	//
	// - hotDataSizeDayGrowthRatio: the day-over-day growth rate of the hot data size. Hot data refers to data accessed within the last 7 days.
	//
	// - warmDataSizeDayGrowthRatio: the day-over-day growth rate of the warm data size. Warm data refers to data not accessed within the last 7 days but accessed within the last 30 days.
	//
	// - coldDataSizeDayGrowthRatio: the day-over-day growth rate of the cold data size. Cold data refers to data not accessed within the last 30 days but accessed within the last 90 days.
	//
	// - freezeDataSizeDayGrowthRatio: the day-over-day growth rate of the frozen data size. Frozen data refers to data not accessed within the last 90 days.
	//
	// - totalDataSizeDayGrowthRatio: the day-over-day growth rate of the total data size.
	//
	// example:
	//
	// totalFileCount
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The sort order. Valid values:
	//
	// - ASC: ascending order.
	//
	// - DESC: descending order.
	//
	// example:
	//
	// ASC
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of table names used to filter the results.
	//
	// example:
	//
	// ["dw.dwd_creta_service_order_long_renew_long_da"]
	TableNames []*string `json:"TableNames,omitempty" xml:"TableNames,omitempty" type:"Repeated"`
}

func (s ListDoctorHiveTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDoctorHiveTablesRequest) GoString() string {
	return s.String()
}

func (s *ListDoctorHiveTablesRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ListDoctorHiveTablesRequest) GetDateTime() *string {
	return s.DateTime
}

func (s *ListDoctorHiveTablesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDoctorHiveTablesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDoctorHiveTablesRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListDoctorHiveTablesRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *ListDoctorHiveTablesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListDoctorHiveTablesRequest) GetTableNames() []*string {
	return s.TableNames
}

func (s *ListDoctorHiveTablesRequest) SetClusterId(v string) *ListDoctorHiveTablesRequest {
	s.ClusterId = &v
	return s
}

func (s *ListDoctorHiveTablesRequest) SetDateTime(v string) *ListDoctorHiveTablesRequest {
	s.DateTime = &v
	return s
}

func (s *ListDoctorHiveTablesRequest) SetMaxResults(v int32) *ListDoctorHiveTablesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDoctorHiveTablesRequest) SetNextToken(v string) *ListDoctorHiveTablesRequest {
	s.NextToken = &v
	return s
}

func (s *ListDoctorHiveTablesRequest) SetOrderBy(v string) *ListDoctorHiveTablesRequest {
	s.OrderBy = &v
	return s
}

func (s *ListDoctorHiveTablesRequest) SetOrderType(v string) *ListDoctorHiveTablesRequest {
	s.OrderType = &v
	return s
}

func (s *ListDoctorHiveTablesRequest) SetRegionId(v string) *ListDoctorHiveTablesRequest {
	s.RegionId = &v
	return s
}

func (s *ListDoctorHiveTablesRequest) SetTableNames(v []*string) *ListDoctorHiveTablesRequest {
	s.TableNames = v
	return s
}

func (s *ListDoctorHiveTablesRequest) Validate() error {
	return dara.Validate(s)
}
