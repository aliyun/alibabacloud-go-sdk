// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDataSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigType(v string) *DescribeDataSourceRequest
	GetConfigType() *string
	SetLang(v string) *DescribeDataSourceRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeDataSourceRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeDataSourceRequest
	GetSourceIp() *string
}

type DescribeDataSourceRequest struct {
	// The type of the data source to retrieve. Set the value to DingTalk.
	//
	// example:
	//
	// DingTalk
	ConfigType *string `json:"ConfigType,omitempty" xml:"ConfigType,omitempty"`
	// Specifies the language type for the request and response messages. Default value: **zh**. Valid values:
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
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 39.155.*.*
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeDataSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataSourceRequest) GoString() string {
	return s.String()
}

func (s *DescribeDataSourceRequest) GetConfigType() *string {
	return s.ConfigType
}

func (s *DescribeDataSourceRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeDataSourceRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeDataSourceRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeDataSourceRequest) SetConfigType(v string) *DescribeDataSourceRequest {
	s.ConfigType = &v
	return s
}

func (s *DescribeDataSourceRequest) SetLang(v string) *DescribeDataSourceRequest {
	s.Lang = &v
	return s
}

func (s *DescribeDataSourceRequest) SetResourceDirectoryAccountId(v int64) *DescribeDataSourceRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeDataSourceRequest) SetSourceIp(v string) *DescribeDataSourceRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeDataSourceRequest) Validate() error {
	return dara.Validate(s)
}
