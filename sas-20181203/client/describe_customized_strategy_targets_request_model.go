// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomizedStrategyTargetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeCustomizedStrategyTargetsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v string) *DescribeCustomizedStrategyTargetsRequest
	GetResourceDirectoryAccountId() *string
	SetSourceIp(v string) *DescribeCustomizedStrategyTargetsRequest
	GetSourceIp() *string
}

type DescribeCustomizedStrategyTargetsRequest struct {
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource directory folder (Alibaba Cloud account).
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
	// 39.170.43.**
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeCustomizedStrategyTargetsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomizedStrategyTargetsRequest) GoString() string {
	return s.String()
}

func (s *DescribeCustomizedStrategyTargetsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeCustomizedStrategyTargetsRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCustomizedStrategyTargetsRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeCustomizedStrategyTargetsRequest) SetLang(v string) *DescribeCustomizedStrategyTargetsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeCustomizedStrategyTargetsRequest) SetResourceDirectoryAccountId(v string) *DescribeCustomizedStrategyTargetsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCustomizedStrategyTargetsRequest) SetSourceIp(v string) *DescribeCustomizedStrategyTargetsRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeCustomizedStrategyTargetsRequest) Validate() error {
	return dara.Validate(s)
}
