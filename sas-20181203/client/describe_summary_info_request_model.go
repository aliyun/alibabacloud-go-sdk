// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSummaryInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeSummaryInfoRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v string) *DescribeSummaryInfoRequest
	GetResourceDirectoryAccountId() *string
	SetSourceIp(v string) *DescribeSummaryInfoRequest
	GetSourceIp() *string
}

type DescribeSummaryInfoRequest struct {
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 192.168.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeSummaryInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeSummaryInfoRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeSummaryInfoRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSummaryInfoRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSummaryInfoRequest) SetLang(v string) *DescribeSummaryInfoRequest {
	s.Lang = &v
	return s
}

func (s *DescribeSummaryInfoRequest) SetResourceDirectoryAccountId(v string) *DescribeSummaryInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSummaryInfoRequest) SetSourceIp(v string) *DescribeSummaryInfoRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSummaryInfoRequest) Validate() error {
	return dara.Validate(s)
}
