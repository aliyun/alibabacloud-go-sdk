// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNoticeConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizType(v string) *DescribeNoticeConfigRequest
	GetBizType() *string
	SetResourceDirectoryAccountId(v int64) *DescribeNoticeConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeNoticeConfigRequest
	GetSourceIp() *string
}

type DescribeNoticeConfigRequest struct {
	// The notification configuration type. Valid values:
	//
	// - **Default (not specified)**: text message, email, and internal message.
	//
	// - **cms**: CloudMonitor push notifications.
	//
	// example:
	//
	// cms
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 60.191.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeNoticeConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeNoticeConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeNoticeConfigRequest) GetBizType() *string {
	return s.BizType
}

func (s *DescribeNoticeConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeNoticeConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeNoticeConfigRequest) SetBizType(v string) *DescribeNoticeConfigRequest {
	s.BizType = &v
	return s
}

func (s *DescribeNoticeConfigRequest) SetResourceDirectoryAccountId(v int64) *DescribeNoticeConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeNoticeConfigRequest) SetSourceIp(v string) *DescribeNoticeConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeNoticeConfigRequest) Validate() error {
	return dara.Validate(s)
}
