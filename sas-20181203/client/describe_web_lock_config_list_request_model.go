// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockConfigListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DescribeWebLockConfigListRequest
	GetId() *int64
	SetLang(v string) *DescribeWebLockConfigListRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockConfigListRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeWebLockConfigListRequest
	GetSourceIp() *string
	SetUuid(v string) *DescribeWebLockConfigListRequest
	GetUuid() *string
}

type DescribeWebLockConfigListRequest struct {
	// The ID of the protected directory configuration.
	//
	// example:
	//
	// 1404656
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member account in the resource directory, which is an Alibaba Cloud account.
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 123.24.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The UUID of the server whose protection settings you want to query.
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// inet-1234567****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribeWebLockConfigListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockConfigListRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockConfigListRequest) GetId() *int64 {
	return s.Id
}

func (s *DescribeWebLockConfigListRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeWebLockConfigListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockConfigListRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeWebLockConfigListRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeWebLockConfigListRequest) SetId(v int64) *DescribeWebLockConfigListRequest {
	s.Id = &v
	return s
}

func (s *DescribeWebLockConfigListRequest) SetLang(v string) *DescribeWebLockConfigListRequest {
	s.Lang = &v
	return s
}

func (s *DescribeWebLockConfigListRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockConfigListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockConfigListRequest) SetSourceIp(v string) *DescribeWebLockConfigListRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeWebLockConfigListRequest) SetUuid(v string) *DescribeWebLockConfigListRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeWebLockConfigListRequest) Validate() error {
	return dara.Validate(s)
}
