// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUserSettingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v string) *DescribeUserSettingRequest
	GetResourceDirectoryAccountId() *string
	SetSourceIp(v string) *DescribeUserSettingRequest
	GetSourceIp() *string
}

type DescribeUserSettingRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 112.94.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeUserSettingRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUserSettingRequest) GoString() string {
	return s.String()
}

func (s *DescribeUserSettingRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeUserSettingRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeUserSettingRequest) SetResourceDirectoryAccountId(v string) *DescribeUserSettingRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeUserSettingRequest) SetSourceIp(v string) *DescribeUserSettingRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeUserSettingRequest) Validate() error {
	return dara.Validate(s)
}
