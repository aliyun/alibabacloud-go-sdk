// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeDomainCountRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeDomainCountRequest
	GetSourceIp() *string
}

type DescribeDomainCountRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 192.172.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeDomainCountRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainCountRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeDomainCountRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeDomainCountRequest) SetResourceDirectoryAccountId(v int64) *DescribeDomainCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeDomainCountRequest) SetSourceIp(v string) *DescribeDomainCountRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeDomainCountRequest) Validate() error {
	return dara.Validate(s)
}
