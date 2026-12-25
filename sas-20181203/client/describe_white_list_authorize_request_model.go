// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWhiteListAuthorizeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeWhiteListAuthorizeRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeWhiteListAuthorizeRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeWhiteListAuthorizeRequest
	GetSourceIp() *string
}

type DescribeWhiteListAuthorizeRequest struct {
	// The language type for the request and response messages. Default value: **zh**. Valid values:
	//
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically obtains this value.
	//
	// example:
	//
	// 180.119.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeWhiteListAuthorizeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWhiteListAuthorizeRequest) GoString() string {
	return s.String()
}

func (s *DescribeWhiteListAuthorizeRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeWhiteListAuthorizeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWhiteListAuthorizeRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeWhiteListAuthorizeRequest) SetLang(v string) *DescribeWhiteListAuthorizeRequest {
	s.Lang = &v
	return s
}

func (s *DescribeWhiteListAuthorizeRequest) SetResourceDirectoryAccountId(v int64) *DescribeWhiteListAuthorizeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWhiteListAuthorizeRequest) SetSourceIp(v string) *DescribeWhiteListAuthorizeRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeWhiteListAuthorizeRequest) Validate() error {
	return dara.Validate(s)
}
