// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDefaultKeyInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeDefaultKeyInfoRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeDefaultKeyInfoRequest
	GetSourceIp() *string
}

type DescribeDefaultKeyInfoRequest struct {
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 58.246.73.***
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeDefaultKeyInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDefaultKeyInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeDefaultKeyInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeDefaultKeyInfoRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeDefaultKeyInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeDefaultKeyInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeDefaultKeyInfoRequest) SetSourceIp(v string) *DescribeDefaultKeyInfoRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeDefaultKeyInfoRequest) Validate() error {
	return dara.Validate(s)
}
