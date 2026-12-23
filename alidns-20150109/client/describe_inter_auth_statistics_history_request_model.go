// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInterAuthStatisticsHistoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainName(v string) *DescribeInterAuthStatisticsHistoryRequest
	GetDomainName() *string
	SetEndTimestamp(v int64) *DescribeInterAuthStatisticsHistoryRequest
	GetEndTimestamp() *int64
	SetRcode(v string) *DescribeInterAuthStatisticsHistoryRequest
	GetRcode() *string
	SetServerRegion(v string) *DescribeInterAuthStatisticsHistoryRequest
	GetServerRegion() *string
	SetStartTimestamp(v int64) *DescribeInterAuthStatisticsHistoryRequest
	GetStartTimestamp() *int64
	SetStatisticalType(v string) *DescribeInterAuthStatisticsHistoryRequest
	GetStatisticalType() *string
	SetZoneName(v string) *DescribeInterAuthStatisticsHistoryRequest
	GetZoneName() *string
}

type DescribeInterAuthStatisticsHistoryRequest struct {
	// The domain name. Subdomain resolution statistics are supported. <props="china">You can call the [DescribeDomains](https://www.alibabacloud.com/help/en/dns/api-alidns-2015-01-09-describedomains) operation to obtain the domain name.
	//
	// <props="intl">You can call the [DescribeDomains](https://www.alibabacloud.com/help/zh/dns/api-alidns-2015-01-09-describedomains?spm=a2c63.p38356.help-menu-search-29697.d_0) operation to obtain the domain name.
	//
	// example:
	//
	// www.example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The end time of the query. The value is a timestamp in milliseconds.
	//
	// 	Warning: If the query time span is large and the volume of DNS resolution logs for the queried domain name is excessive, the query may time out or return inaccurate results.
	//
	// example:
	//
	// 1741526400000
	EndTimestamp *int64 `json:"EndTimestamp,omitempty" xml:"EndTimestamp,omitempty"`
	// The DNS response code.
	//
	// example:
	//
	// 0
	Rcode *string `json:"Rcode,omitempty" xml:"Rcode,omitempty"`
	// The region of the DNS resolution cluster.
	//
	// example:
	//
	// ap-southeast-3
	ServerRegion *string `json:"ServerRegion,omitempty" xml:"ServerRegion,omitempty"`
	// The start time of the query. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1474335170000
	StartTimestamp *int64 `json:"StartTimestamp,omitempty" xml:"StartTimestamp,omitempty"`
	// The type of the statistical metric.
	//
	// example:
	//
	// PROTOCOL
	//
	// Others:
	//
	// PROTOCOL: statistics on DNS requests by UDP and TCP protocols (only for global domain name statistics)
	//
	// QTYPE: distribution of DNS request record types, such as A, AAAA, CNAME, and MX
	//
	// RCODE: statistics on DNS negative responses
	//
	// SUCCESS_RATIO: average DNS resolution success rate (Resolution success rate = Number of valid responses matching the requested record type (QTYPE) / Total number of resolutions)
	//
	// REQUEST: statistics on DNS request volume, showing the QPS trend
	StatisticalType *string `json:"StatisticalType,omitempty" xml:"StatisticalType,omitempty"`
	// The zone name.
	//
	// example:
	//
	// example.com
	ZoneName *string `json:"ZoneName,omitempty" xml:"ZoneName,omitempty"`
}

func (s DescribeInterAuthStatisticsHistoryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInterAuthStatisticsHistoryRequest) GoString() string {
	return s.String()
}

func (s *DescribeInterAuthStatisticsHistoryRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeInterAuthStatisticsHistoryRequest) GetEndTimestamp() *int64 {
	return s.EndTimestamp
}

func (s *DescribeInterAuthStatisticsHistoryRequest) GetRcode() *string {
	return s.Rcode
}

func (s *DescribeInterAuthStatisticsHistoryRequest) GetServerRegion() *string {
	return s.ServerRegion
}

func (s *DescribeInterAuthStatisticsHistoryRequest) GetStartTimestamp() *int64 {
	return s.StartTimestamp
}

func (s *DescribeInterAuthStatisticsHistoryRequest) GetStatisticalType() *string {
	return s.StatisticalType
}

func (s *DescribeInterAuthStatisticsHistoryRequest) GetZoneName() *string {
	return s.ZoneName
}

func (s *DescribeInterAuthStatisticsHistoryRequest) SetDomainName(v string) *DescribeInterAuthStatisticsHistoryRequest {
	s.DomainName = &v
	return s
}

func (s *DescribeInterAuthStatisticsHistoryRequest) SetEndTimestamp(v int64) *DescribeInterAuthStatisticsHistoryRequest {
	s.EndTimestamp = &v
	return s
}

func (s *DescribeInterAuthStatisticsHistoryRequest) SetRcode(v string) *DescribeInterAuthStatisticsHistoryRequest {
	s.Rcode = &v
	return s
}

func (s *DescribeInterAuthStatisticsHistoryRequest) SetServerRegion(v string) *DescribeInterAuthStatisticsHistoryRequest {
	s.ServerRegion = &v
	return s
}

func (s *DescribeInterAuthStatisticsHistoryRequest) SetStartTimestamp(v int64) *DescribeInterAuthStatisticsHistoryRequest {
	s.StartTimestamp = &v
	return s
}

func (s *DescribeInterAuthStatisticsHistoryRequest) SetStatisticalType(v string) *DescribeInterAuthStatisticsHistoryRequest {
	s.StatisticalType = &v
	return s
}

func (s *DescribeInterAuthStatisticsHistoryRequest) SetZoneName(v string) *DescribeInterAuthStatisticsHistoryRequest {
	s.ZoneName = &v
	return s
}

func (s *DescribeInterAuthStatisticsHistoryRequest) Validate() error {
	return dara.Validate(s)
}
