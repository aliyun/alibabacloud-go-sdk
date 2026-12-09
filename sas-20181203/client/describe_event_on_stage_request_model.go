// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeEventOnStageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeEventOnStageRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeEventOnStageRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeEventOnStageRequest struct {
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
	// The ID of the Alibaba Cloud account to which the member accounts in the resource folder belong.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeEventOnStageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeEventOnStageRequest) GoString() string {
	return s.String()
}

func (s *DescribeEventOnStageRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeEventOnStageRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeEventOnStageRequest) SetLang(v string) *DescribeEventOnStageRequest {
	s.Lang = &v
	return s
}

func (s *DescribeEventOnStageRequest) SetResourceDirectoryAccountId(v int64) *DescribeEventOnStageRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeEventOnStageRequest) Validate() error {
	return dara.Validate(s)
}
