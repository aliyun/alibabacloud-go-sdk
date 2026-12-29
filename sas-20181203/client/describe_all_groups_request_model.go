// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAllGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeAllGroupsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v string) *DescribeAllGroupsRequest
	GetResourceDirectoryAccountId() *string
}

type DescribeAllGroupsRequest struct {
	// The language of the request and response messages. Default value: **zh**. Valid values:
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
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeAllGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAllGroupsRequest) GoString() string {
	return s.String()
}

func (s *DescribeAllGroupsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeAllGroupsRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAllGroupsRequest) SetLang(v string) *DescribeAllGroupsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeAllGroupsRequest) SetResourceDirectoryAccountId(v string) *DescribeAllGroupsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAllGroupsRequest) Validate() error {
	return dara.Validate(s)
}
