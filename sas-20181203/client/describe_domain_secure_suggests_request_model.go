// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainSecureSuggestsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeDomainSecureSuggestsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeDomainSecureSuggestsRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeDomainSecureSuggestsRequest
	GetSourceIp() *string
}

type DescribeDomainSecureSuggestsRequest struct {
	// Specifies the language for requests and responses. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >To obtain this parameter, invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 218.249.*.*
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeDomainSecureSuggestsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainSecureSuggestsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainSecureSuggestsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeDomainSecureSuggestsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeDomainSecureSuggestsRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeDomainSecureSuggestsRequest) SetLang(v string) *DescribeDomainSecureSuggestsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeDomainSecureSuggestsRequest) SetResourceDirectoryAccountId(v int64) *DescribeDomainSecureSuggestsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeDomainSecureSuggestsRequest) SetSourceIp(v string) *DescribeDomainSecureSuggestsRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeDomainSecureSuggestsRequest) Validate() error {
	return dara.Validate(s)
}
