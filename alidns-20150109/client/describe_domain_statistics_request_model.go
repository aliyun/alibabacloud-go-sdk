// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainName(v string) *DescribeDomainStatisticsRequest
	GetDomainName() *string
	SetDomainType(v string) *DescribeDomainStatisticsRequest
	GetDomainType() *string
	SetEndDate(v string) *DescribeDomainStatisticsRequest
	GetEndDate() *string
	SetLang(v string) *DescribeDomainStatisticsRequest
	GetLang() *string
	SetStartDate(v string) *DescribeDomainStatisticsRequest
	GetStartDate() *string
}

type DescribeDomainStatisticsRequest struct {
	// The domain name. <props="china">You can call the [DescribeDomains](https://www.alibabacloud.com/help/en/dns/api-alidns-2015-01-09-describedomains) operation to query the domain name.
	//
	// <props="intl">You can call the [DescribeDomains](https://www.alibabacloud.com/help/zh/dns/api-alidns-2015-01-09-describedomains?spm=a2c63.p38356.help-menu-search-29697.d_0) operation to query the domain name.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The domain name type. Valid values:
	//
	// - PUBLIC: authoritative hosted domain name (default)
	//
	// - CACHE: authoritative proxy domain name
	//
	// example:
	//
	// PUBLIC
	DomainType *string `json:"DomainType,omitempty" xml:"DomainType,omitempty"`
	// The end time of the query. Format: **YYYY-MM-DD**.
	//
	// The default value is the current day.
	//
	// example:
	//
	// 2019-07-04
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The language of the request and response messages.
	//
	// - **zh*	- (default): Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The start time of the query. Format: **YYYY-MM-DD**.
	//
	// You can only query records from the last 90 days. Specifically, `StartDate >= Now - 90`.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2019-07-04
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
}

func (s DescribeDomainStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainStatisticsRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeDomainStatisticsRequest) GetDomainType() *string {
	return s.DomainType
}

func (s *DescribeDomainStatisticsRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *DescribeDomainStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeDomainStatisticsRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *DescribeDomainStatisticsRequest) SetDomainName(v string) *DescribeDomainStatisticsRequest {
	s.DomainName = &v
	return s
}

func (s *DescribeDomainStatisticsRequest) SetDomainType(v string) *DescribeDomainStatisticsRequest {
	s.DomainType = &v
	return s
}

func (s *DescribeDomainStatisticsRequest) SetEndDate(v string) *DescribeDomainStatisticsRequest {
	s.EndDate = &v
	return s
}

func (s *DescribeDomainStatisticsRequest) SetLang(v string) *DescribeDomainStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeDomainStatisticsRequest) SetStartDate(v string) *DescribeDomainStatisticsRequest {
	s.StartDate = &v
	return s
}

func (s *DescribeDomainStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
