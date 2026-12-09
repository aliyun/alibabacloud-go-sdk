// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTableAccessCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeTableAccessCountRequest
	GetDBClusterId() *string
	SetOrder(v string) *DescribeTableAccessCountRequest
	GetOrder() *string
	SetPageNumber(v int32) *DescribeTableAccessCountRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeTableAccessCountRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeTableAccessCountRequest
	GetRegionId() *string
	SetStartTime(v string) *DescribeTableAccessCountRequest
	GetStartTime() *string
	SetTableName(v string) *DescribeTableAccessCountRequest
	GetTableName() *string
}

type DescribeTableAccessCountRequest struct {
	// The cluster ID.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the details of all AnalyticDB for MySQL clusters in a specified region, including the cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp1r053byu48p****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// Sorts the query results by a specified field. The value is a JSON string. Example: `[{"Field":"TableSchema","Type":"Asc"}]`. where:
	//
	// - `Field`: the field by which to sort the results. Valid values:
	//
	//     - `TableSchema`: the name of the database to which the table belongs.
	//
	//     - `TableName`: the table name.
	//
	//     - `AccessCount`: the number of accesses to the table.
	//
	// - `Type`: the sort order. Valid values:
	//
	//     - `Asc`: ascending order.
	//
	//     - `Desc`: descending order.
	//
	// > If you do not specify this parameter, the results are sorted in ascending order by the database to which the table belongs.
	//
	// example:
	//
	// [{"Field":"TableSchema","Type":"Asc"}]
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The page number. The value must be a positive integer that does not exceed the maximum value of the Integer data type. Default value: **1**.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. The value must be a positive integer. Default value: **30**.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID.
	//
	// > You can call the [DescribeRegions](https://help.aliyun.com/document_detail/143074.html) operation to query the regions and zones supported by AnalyticDB for MySQL, including the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The date to be queried. The date must be in the <i>yyyy-MM-dd</i> format (UTC).
	//
	// > You can query only data within the last 30 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-08-30
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The name of the target table.
	//
	// > If this parameter is left empty, the access frequency data of all tables in the cluster on the specified date is returned.
	//
	// example:
	//
	// CUSTOMER
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
}

func (s DescribeTableAccessCountRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTableAccessCountRequest) GoString() string {
	return s.String()
}

func (s *DescribeTableAccessCountRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeTableAccessCountRequest) GetOrder() *string {
	return s.Order
}

func (s *DescribeTableAccessCountRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeTableAccessCountRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeTableAccessCountRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeTableAccessCountRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeTableAccessCountRequest) GetTableName() *string {
	return s.TableName
}

func (s *DescribeTableAccessCountRequest) SetDBClusterId(v string) *DescribeTableAccessCountRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeTableAccessCountRequest) SetOrder(v string) *DescribeTableAccessCountRequest {
	s.Order = &v
	return s
}

func (s *DescribeTableAccessCountRequest) SetPageNumber(v int32) *DescribeTableAccessCountRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeTableAccessCountRequest) SetPageSize(v int32) *DescribeTableAccessCountRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeTableAccessCountRequest) SetRegionId(v string) *DescribeTableAccessCountRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeTableAccessCountRequest) SetStartTime(v string) *DescribeTableAccessCountRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeTableAccessCountRequest) SetTableName(v string) *DescribeTableAccessCountRequest {
	s.TableName = &v
	return s
}

func (s *DescribeTableAccessCountRequest) Validate() error {
	return dara.Validate(s)
}
