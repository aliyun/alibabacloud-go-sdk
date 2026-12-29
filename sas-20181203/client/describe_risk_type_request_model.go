// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRiskTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeRiskTypeRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v string) *DescribeRiskTypeRequest
	GetResourceDirectoryAccountId() *string
	SetSource(v string) *DescribeRiskTypeRequest
	GetSource() *string
	SetSourceIp(v string) *DescribeRiskTypeRequest
	GetSourceIp() *string
}

type DescribeRiskTypeRequest struct {
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The data source. Valid values:
	//
	// - **default**: server baseline
	//
	// - **agentless**: agentless baseline
	//
	// example:
	//
	// agentless
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 192.168.X.X
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeRiskTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRiskTypeRequest) GoString() string {
	return s.String()
}

func (s *DescribeRiskTypeRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeRiskTypeRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeRiskTypeRequest) GetSource() *string {
	return s.Source
}

func (s *DescribeRiskTypeRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeRiskTypeRequest) SetLang(v string) *DescribeRiskTypeRequest {
	s.Lang = &v
	return s
}

func (s *DescribeRiskTypeRequest) SetResourceDirectoryAccountId(v string) *DescribeRiskTypeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeRiskTypeRequest) SetSource(v string) *DescribeRiskTypeRequest {
	s.Source = &v
	return s
}

func (s *DescribeRiskTypeRequest) SetSourceIp(v string) *DescribeRiskTypeRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeRiskTypeRequest) Validate() error {
	return dara.Validate(s)
}
