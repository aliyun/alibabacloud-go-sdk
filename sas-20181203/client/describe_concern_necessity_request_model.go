// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeConcernNecessityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeConcernNecessityRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v string) *DescribeConcernNecessityRequest
	GetResourceDirectoryAccountId() *string
}

type DescribeConcernNecessityRequest struct {
	// The language of the request and response.
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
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
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeConcernNecessityRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeConcernNecessityRequest) GoString() string {
	return s.String()
}

func (s *DescribeConcernNecessityRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeConcernNecessityRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeConcernNecessityRequest) SetLang(v string) *DescribeConcernNecessityRequest {
	s.Lang = &v
	return s
}

func (s *DescribeConcernNecessityRequest) SetResourceDirectoryAccountId(v string) *DescribeConcernNecessityRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeConcernNecessityRequest) Validate() error {
	return dara.Validate(s)
}
