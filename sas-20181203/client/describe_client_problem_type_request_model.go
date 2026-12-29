// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeClientProblemTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeClientProblemTypeRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeClientProblemTypeRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeClientProblemTypeRequest struct {
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeClientProblemTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeClientProblemTypeRequest) GoString() string {
	return s.String()
}

func (s *DescribeClientProblemTypeRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeClientProblemTypeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeClientProblemTypeRequest) SetLang(v string) *DescribeClientProblemTypeRequest {
	s.Lang = &v
	return s
}

func (s *DescribeClientProblemTypeRequest) SetResourceDirectoryAccountId(v int64) *DescribeClientProblemTypeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeClientProblemTypeRequest) Validate() error {
	return dara.Validate(s)
}
