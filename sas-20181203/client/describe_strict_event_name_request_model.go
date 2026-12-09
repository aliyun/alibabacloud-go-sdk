// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStrictEventNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeStrictEventNameRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeStrictEventNameRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeStrictEventNameRequest struct {
	// Specifies the language type for requests and responses. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member account in the resource directory. The ID is an Alibaba Cloud account ID.
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeStrictEventNameRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeStrictEventNameRequest) GoString() string {
	return s.String()
}

func (s *DescribeStrictEventNameRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeStrictEventNameRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeStrictEventNameRequest) SetLang(v string) *DescribeStrictEventNameRequest {
	s.Lang = &v
	return s
}

func (s *DescribeStrictEventNameRequest) SetResourceDirectoryAccountId(v int64) *DescribeStrictEventNameRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeStrictEventNameRequest) Validate() error {
	return dara.Validate(s)
}
