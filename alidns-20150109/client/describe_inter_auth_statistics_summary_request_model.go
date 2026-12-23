// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInterAuthStatisticsSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirection(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetDirection() *string
	SetDomainName(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetDomainName() *string
	SetEndTimestamp(v int64) *DescribeInterAuthStatisticsSummaryRequest
	GetEndTimestamp() *int64
	SetGrowType(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetGrowType() *string
	SetOrderBy(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetOrderBy() *string
	SetPageNumber(v int32) *DescribeInterAuthStatisticsSummaryRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeInterAuthStatisticsSummaryRequest
	GetPageSize() *int32
	SetPeriod(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetPeriod() *string
	SetRcode(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetRcode() *string
	SetServerRegion(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetServerRegion() *string
	SetSourceType(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetSourceType() *string
	SetStartTimestamp(v int64) *DescribeInterAuthStatisticsSummaryRequest
	GetStartTimestamp() *int64
	SetStatisticalType(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetStatisticalType() *string
	SetZoneName(v string) *DescribeInterAuthStatisticsSummaryRequest
	GetZoneName() *string
}

type DescribeInterAuthStatisticsSummaryRequest struct {
	// The sort direction. Valid values:
	//
	// - DESC: descending order. This is the default value.
	//
	// - ASC: ascending order.
	//
	// example:
	//
	// DESC
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The domain name.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The end time of the query (timestamp, in milliseconds).
	//
	// 	Warning: If the query time span is too large and the volume of resolution logs for the queried domain name is too high, the query may time out or return inaccurate results.
	//
	// example:
	//
	// 1741526400000
	EndTimestamp *int64 `json:"EndTimestamp,omitempty" xml:"EndTimestamp,omitempty"`
	// The growth type used in the report for subdomains with sudden spikes or drops in request volume.
	//
	// example:
	//
	// up
	//
	// down
	GrowType *string `json:"GrowType,omitempty" xml:"GrowType,omitempty"`
	// The sort parameter. Valid values:
	//
	// - createDate: sorts by creation time. If this parameter is empty, the results are sorted by creation time by default.
	//
	// - expireDate: sorts by expiration time.
	//
	// example:
	//
	// default
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The current page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page in a paged query. Maximum value: 100. Default value: 20.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sampling period. Valid values:
	//
	// - DAY: day.
	//
	// - WEEK: week.
	//
	// - MONTH: month.
	//
	// example:
	//
	// DAY
	Period *string `json:"Period,omitempty" xml:"Period,omitempty"`
	// The DNS response code.
	//
	// example:
	//
	// 0
	Rcode *string `json:"Rcode,omitempty" xml:"Rcode,omitempty"`
	// The region of the resolution cluster.
	//
	// example:
	//
	// ap-southeast-3
	ServerRegion *string `json:"ServerRegion,omitempty" xml:"ServerRegion,omitempty"`
	// The route type. Valid values:
	//
	// - cloud: cloud routes.
	//
	// - local: on-premises routes.
	//
	// example:
	//
	// File
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The start time of the query (timestamp, in milliseconds).
	//
	// example:
	//
	// 1516779348000
	StartTimestamp *int64 `json:"StartTimestamp,omitempty" xml:"StartTimestamp,omitempty"`
	// The type of the statistical metric.
	//
	// example:
	//
	// QTYPE_RATIO
	//
	// Valid values:
	//
	// - QTYPE_RATIO: the proportion of DNS request record types
	//
	// - RCODE_DOMAIN: the top domain names with negative responses
	//
	// - RCODE_SOURCE_IP: the top source IP addresses for a specific domain name with negative responses
	//
	// - REQUEST_ZONE: the ranking of domain name request volumes at the zone level
	//
	// - REQUEST_DOMAIN: the ranking of subdomain request volumes at the domain name level
	//
	// - SOURCE_REGION: the geographical distribution of request sources
	//
	// - SOURCE_ISP: the Internet Service Provider (ISP) distribution of request sources
	//
	// - SOURCE_IP: the details of source IP addresses, including region, ISP, and proportion
	//
	// - LINE_HIT: the details of resolution line hits
	//
	// - LINE_RATIO: the traffic proportion of resolution lines
	StatisticalType *string `json:"StatisticalType,omitempty" xml:"StatisticalType,omitempty"`
	// The zone name.
	//
	// example:
	//
	// example.com
	ZoneName *string `json:"ZoneName,omitempty" xml:"ZoneName,omitempty"`
}

func (s DescribeInterAuthStatisticsSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInterAuthStatisticsSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetDirection() *string {
	return s.Direction
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetEndTimestamp() *int64 {
	return s.EndTimestamp
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetGrowType() *string {
	return s.GrowType
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetPeriod() *string {
	return s.Period
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetRcode() *string {
	return s.Rcode
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetServerRegion() *string {
	return s.ServerRegion
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetStartTimestamp() *int64 {
	return s.StartTimestamp
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetStatisticalType() *string {
	return s.StatisticalType
}

func (s *DescribeInterAuthStatisticsSummaryRequest) GetZoneName() *string {
	return s.ZoneName
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetDirection(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.Direction = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetDomainName(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.DomainName = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetEndTimestamp(v int64) *DescribeInterAuthStatisticsSummaryRequest {
	s.EndTimestamp = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetGrowType(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.GrowType = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetOrderBy(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.OrderBy = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetPageNumber(v int32) *DescribeInterAuthStatisticsSummaryRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetPageSize(v int32) *DescribeInterAuthStatisticsSummaryRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetPeriod(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.Period = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetRcode(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.Rcode = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetServerRegion(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.ServerRegion = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetSourceType(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.SourceType = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetStartTimestamp(v int64) *DescribeInterAuthStatisticsSummaryRequest {
	s.StartTimestamp = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetStatisticalType(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.StatisticalType = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) SetZoneName(v string) *DescribeInterAuthStatisticsSummaryRequest {
	s.ZoneName = &v
	return s
}

func (s *DescribeInterAuthStatisticsSummaryRequest) Validate() error {
	return dara.Validate(s)
}
