// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainSecureStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeDomainSecureStatisticsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeDomainSecureStatisticsRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeDomainSecureStatisticsRequest
	GetSourceIp() *string
}

type DescribeDomainSecureStatisticsRequest struct {
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 113.87.*.*
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeDomainSecureStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainSecureStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainSecureStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeDomainSecureStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeDomainSecureStatisticsRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeDomainSecureStatisticsRequest) SetLang(v string) *DescribeDomainSecureStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeDomainSecureStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeDomainSecureStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeDomainSecureStatisticsRequest) SetSourceIp(v string) *DescribeDomainSecureStatisticsRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeDomainSecureStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
