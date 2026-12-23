// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePdnsThreatStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirection(v string) *DescribePdnsThreatStatisticsRequest
	GetDirection() *string
	SetDomainName(v string) *DescribePdnsThreatStatisticsRequest
	GetDomainName() *string
	SetEndDate(v string) *DescribePdnsThreatStatisticsRequest
	GetEndDate() *string
	SetLang(v string) *DescribePdnsThreatStatisticsRequest
	GetLang() *string
	SetOrderBy(v string) *DescribePdnsThreatStatisticsRequest
	GetOrderBy() *string
	SetPageNumber(v int64) *DescribePdnsThreatStatisticsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribePdnsThreatStatisticsRequest
	GetPageSize() *int64
	SetStartDate(v string) *DescribePdnsThreatStatisticsRequest
	GetStartDate() *string
	SetSubDomain(v string) *DescribePdnsThreatStatisticsRequest
	GetSubDomain() *string
	SetThreatLevel(v string) *DescribePdnsThreatStatisticsRequest
	GetThreatLevel() *string
	SetThreatSourceIp(v string) *DescribePdnsThreatStatisticsRequest
	GetThreatSourceIp() *string
	SetThreatType(v string) *DescribePdnsThreatStatisticsRequest
	GetThreatType() *string
	SetType(v string) *DescribePdnsThreatStatisticsRequest
	GetType() *string
}

type DescribePdnsThreatStatisticsRequest struct {
	// The sort order. Valid values: ASC for ascending order and DESC for descending order.
	//
	// example:
	//
	// DESC
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The primary domain name.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The end date of the query. Format: YYYY-MM-DD.
	//
	// example:
	//
	// 2024-07-01
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// Specifies the language of the request and response. Valid values: zh for Chinese and en for English. Default value: zh.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The field used to sort results. Valid values: totalCount, domainCount, latestThreatTime, and timestamp.
	//
	// example:
	//
	// totalCount
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return per page in a paging query.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start date of the query. Format: YYYY-MM-DD.
	//
	// example:
	//
	// 2024-06-14
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The subdomain name.
	//
	// example:
	//
	// www.example.com
	SubDomain *string `json:"SubDomain,omitempty" xml:"SubDomain,omitempty"`
	// The threat level used to filter results.
	//
	// example:
	//
	// HIGH
	ThreatLevel *string `json:"ThreatLevel,omitempty" xml:"ThreatLevel,omitempty"`
	// The source IP address of the threat request used to filter results.
	//
	// example:
	//
	// 192.168.1.1
	ThreatSourceIp *string `json:"ThreatSourceIp,omitempty" xml:"ThreatSourceIp,omitempty"`
	// The threat type used to filter results.
	//
	// example:
	//
	// MALWARE
	ThreatType *string `json:"ThreatType,omitempty" xml:"ThreatType,omitempty"`
	// The type of the threat statistics list. Valid values: DOMAIN, SUB_DOMAIN, THREAT_EVENT, THREAT_SOURCE, and THREAT_DETAIL.
	//
	// example:
	//
	// DOMAIN
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribePdnsThreatStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePdnsThreatStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribePdnsThreatStatisticsRequest) GetDirection() *string {
	return s.Direction
}

func (s *DescribePdnsThreatStatisticsRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribePdnsThreatStatisticsRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *DescribePdnsThreatStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribePdnsThreatStatisticsRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *DescribePdnsThreatStatisticsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribePdnsThreatStatisticsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribePdnsThreatStatisticsRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *DescribePdnsThreatStatisticsRequest) GetSubDomain() *string {
	return s.SubDomain
}

func (s *DescribePdnsThreatStatisticsRequest) GetThreatLevel() *string {
	return s.ThreatLevel
}

func (s *DescribePdnsThreatStatisticsRequest) GetThreatSourceIp() *string {
	return s.ThreatSourceIp
}

func (s *DescribePdnsThreatStatisticsRequest) GetThreatType() *string {
	return s.ThreatType
}

func (s *DescribePdnsThreatStatisticsRequest) GetType() *string {
	return s.Type
}

func (s *DescribePdnsThreatStatisticsRequest) SetDirection(v string) *DescribePdnsThreatStatisticsRequest {
	s.Direction = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetDomainName(v string) *DescribePdnsThreatStatisticsRequest {
	s.DomainName = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetEndDate(v string) *DescribePdnsThreatStatisticsRequest {
	s.EndDate = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetLang(v string) *DescribePdnsThreatStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetOrderBy(v string) *DescribePdnsThreatStatisticsRequest {
	s.OrderBy = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetPageNumber(v int64) *DescribePdnsThreatStatisticsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetPageSize(v int64) *DescribePdnsThreatStatisticsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetStartDate(v string) *DescribePdnsThreatStatisticsRequest {
	s.StartDate = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetSubDomain(v string) *DescribePdnsThreatStatisticsRequest {
	s.SubDomain = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetThreatLevel(v string) *DescribePdnsThreatStatisticsRequest {
	s.ThreatLevel = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetThreatSourceIp(v string) *DescribePdnsThreatStatisticsRequest {
	s.ThreatSourceIp = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetThreatType(v string) *DescribePdnsThreatStatisticsRequest {
	s.ThreatType = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) SetType(v string) *DescribePdnsThreatStatisticsRequest {
	s.Type = &v
	return s
}

func (s *DescribePdnsThreatStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
