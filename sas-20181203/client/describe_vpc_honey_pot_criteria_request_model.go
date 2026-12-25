// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVpcHoneyPotCriteriaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeVpcHoneyPotCriteriaRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeVpcHoneyPotCriteriaRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeVpcHoneyPotCriteriaRequest struct {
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
	// The ID of member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeVpcHoneyPotCriteriaRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVpcHoneyPotCriteriaRequest) GoString() string {
	return s.String()
}

func (s *DescribeVpcHoneyPotCriteriaRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeVpcHoneyPotCriteriaRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVpcHoneyPotCriteriaRequest) SetLang(v string) *DescribeVpcHoneyPotCriteriaRequest {
	s.Lang = &v
	return s
}

func (s *DescribeVpcHoneyPotCriteriaRequest) SetResourceDirectoryAccountId(v int64) *DescribeVpcHoneyPotCriteriaRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVpcHoneyPotCriteriaRequest) Validate() error {
	return dara.Validate(s)
}
