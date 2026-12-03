// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainH2FingerprintRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *DescribeDomainH2FingerprintRequest
	GetDomain() *string
	SetEndTime(v int64) *DescribeDomainH2FingerprintRequest
	GetEndTime() *int64
	SetLimit(v int64) *DescribeDomainH2FingerprintRequest
	GetLimit() *int64
	SetQueryType(v string) *DescribeDomainH2FingerprintRequest
	GetQueryType() *string
	SetStartTime(v int64) *DescribeDomainH2FingerprintRequest
	GetStartTime() *int64
}

type DescribeDomainH2FingerprintRequest struct {
	// The domain name of the website service.
	//
	// > You can invoke [DescribeDomains](https://help.aliyun.com/document_detail/91724.html) to query the domain names of all website services that are added to Anti-DDoS Pro and Anti-DDoS Premium.
	//
	// example:
	//
	// example.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The end time of the query. The value is a UNIX timestamp. Unit: seconds.
	//
	// > The time must be specified in whole minutes.
	//
	// example:
	//
	// 1726318200
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The number of entries to return.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	Limit *int64 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The source of the queried data. Valid values:
	//
	// - **block**: statistics on blocked access sources.
	//
	// - **visit**: statistics on normal access sources.
	//
	// example:
	//
	// block
	QueryType *string `json:"QueryType,omitempty" xml:"QueryType,omitempty"`
	// The start time of the query. The value is a UNIX timestamp. Unit: seconds.
	//
	// > The time must be specified in whole minutes.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1716435180
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeDomainH2FingerprintRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainH2FingerprintRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainH2FingerprintRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeDomainH2FingerprintRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeDomainH2FingerprintRequest) GetLimit() *int64 {
	return s.Limit
}

func (s *DescribeDomainH2FingerprintRequest) GetQueryType() *string {
	return s.QueryType
}

func (s *DescribeDomainH2FingerprintRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeDomainH2FingerprintRequest) SetDomain(v string) *DescribeDomainH2FingerprintRequest {
	s.Domain = &v
	return s
}

func (s *DescribeDomainH2FingerprintRequest) SetEndTime(v int64) *DescribeDomainH2FingerprintRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeDomainH2FingerprintRequest) SetLimit(v int64) *DescribeDomainH2FingerprintRequest {
	s.Limit = &v
	return s
}

func (s *DescribeDomainH2FingerprintRequest) SetQueryType(v string) *DescribeDomainH2FingerprintRequest {
	s.QueryType = &v
	return s
}

func (s *DescribeDomainH2FingerprintRequest) SetStartTime(v int64) *DescribeDomainH2FingerprintRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeDomainH2FingerprintRequest) Validate() error {
	return dara.Validate(s)
}
