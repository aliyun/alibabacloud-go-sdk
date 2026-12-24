// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainName(v string) *DescribeDomainDetailRequest
	GetDomainName() *string
	SetResourceDirectoryAccountId(v int64) *DescribeDomainDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeDomainDetailRequest
	GetSourceIp() *string
}

type DescribeDomainDetailRequest struct {
	// The domain name or website name to query.
	//
	// > Fuzzy match is not supported. You must enter the complete domain name or website name.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.com
	DomainName                 *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 1.2.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeDomainDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainDetailRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainDetailRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeDomainDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeDomainDetailRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeDomainDetailRequest) SetDomainName(v string) *DescribeDomainDetailRequest {
	s.DomainName = &v
	return s
}

func (s *DescribeDomainDetailRequest) SetResourceDirectoryAccountId(v int64) *DescribeDomainDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeDomainDetailRequest) SetSourceIp(v string) *DescribeDomainDetailRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeDomainDetailRequest) Validate() error {
	return dara.Validate(s)
}
