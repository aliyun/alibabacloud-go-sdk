// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePairDrillsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDrillId(v string) *DescribePairDrillsRequest
	GetDrillId() *string
	SetMaxResults(v int64) *DescribePairDrillsRequest
	GetMaxResults() *int64
	SetNextToken(v string) *DescribePairDrillsRequest
	GetNextToken() *string
	SetPageNumber(v int32) *DescribePairDrillsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribePairDrillsRequest
	GetPageSize() *int32
	SetPairId(v string) *DescribePairDrillsRequest
	GetPairId() *string
	SetRegionId(v string) *DescribePairDrillsRequest
	GetRegionId() *string
}

type DescribePairDrillsRequest struct {
	// The drill ID.
	//
	// example:
	//
	// drill-xxxx
	DrillId *string `json:"DrillId,omitempty" xml:"DrillId,omitempty"`
	// The maximum number of entries to return in the current call. This parameter can be used together with the NextToken parameter.
	//
	// Valid values: 1 to 500.
	//
	// Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The query token. The value is the NextToken parameter value returned by the previous call to this operation. You do not need to specify this parameter for the first call. If NextToken is specified, the PageSize and PageNumber request parameters become invalid, and the TotalCount value in the response data is invalid.
	//
	// example:
	//
	// AAAAAdDWBF2****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number for a paging query.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of rows per page for a paging query. Valid values: 1 to 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The replication pair ID. You can call the [DescribeDiskReplicaPairs](https://help.aliyun.com/document_detail/354206.html) operation to query the list of asynchronous replication pairs and obtain the replication pair ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pair-xxxx
	PairId *string `json:"PairId,omitempty" xml:"PairId,omitempty"`
	// The region ID of the primary or secondary disk in the asynchronous replication pair. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/354276.html) operation to query the regions that support the asynchronous replication feature.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribePairDrillsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePairDrillsRequest) GoString() string {
	return s.String()
}

func (s *DescribePairDrillsRequest) GetDrillId() *string {
	return s.DrillId
}

func (s *DescribePairDrillsRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *DescribePairDrillsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribePairDrillsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribePairDrillsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribePairDrillsRequest) GetPairId() *string {
	return s.PairId
}

func (s *DescribePairDrillsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribePairDrillsRequest) SetDrillId(v string) *DescribePairDrillsRequest {
	s.DrillId = &v
	return s
}

func (s *DescribePairDrillsRequest) SetMaxResults(v int64) *DescribePairDrillsRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribePairDrillsRequest) SetNextToken(v string) *DescribePairDrillsRequest {
	s.NextToken = &v
	return s
}

func (s *DescribePairDrillsRequest) SetPageNumber(v int32) *DescribePairDrillsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribePairDrillsRequest) SetPageSize(v int32) *DescribePairDrillsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribePairDrillsRequest) SetPairId(v string) *DescribePairDrillsRequest {
	s.PairId = &v
	return s
}

func (s *DescribePairDrillsRequest) SetRegionId(v string) *DescribePairDrillsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribePairDrillsRequest) Validate() error {
	return dara.Validate(s)
}
