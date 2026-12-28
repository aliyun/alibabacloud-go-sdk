// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *DescribeWebLockStatusRequest
	GetFrom() *string
	SetLang(v string) *DescribeWebLockStatusRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockStatusRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeWebLockStatusRequest
	GetSourceIp() *string
}

type DescribeWebLockStatusRequest struct {
	// The identifier of the request source. The value is fixed to sas.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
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
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 221.214.XXX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeWebLockStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockStatusRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeWebLockStatusRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeWebLockStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockStatusRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeWebLockStatusRequest) SetFrom(v string) *DescribeWebLockStatusRequest {
	s.From = &v
	return s
}

func (s *DescribeWebLockStatusRequest) SetLang(v string) *DescribeWebLockStatusRequest {
	s.Lang = &v
	return s
}

func (s *DescribeWebLockStatusRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockStatusRequest) SetSourceIp(v string) *DescribeWebLockStatusRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeWebLockStatusRequest) Validate() error {
	return dara.Validate(s)
}
