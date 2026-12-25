// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDingTalkOnlineTestRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DingTalkOnlineTestRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *DingTalkOnlineTestRequest
	GetResourceDirectoryAccountId() *int64
}

type DingTalkOnlineTestRequest struct {
	// The ID of the DingTalk notification configuration.
	//
	// > You can call the [DescribeDingTalk](~~DescribeDingTalk~~) operation to obtain the ID of the DingTalk notification configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2373
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DingTalkOnlineTestRequest) String() string {
	return dara.Prettify(s)
}

func (s DingTalkOnlineTestRequest) GoString() string {
	return s.String()
}

func (s *DingTalkOnlineTestRequest) GetId() *int64 {
	return s.Id
}

func (s *DingTalkOnlineTestRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DingTalkOnlineTestRequest) SetId(v int64) *DingTalkOnlineTestRequest {
	s.Id = &v
	return s
}

func (s *DingTalkOnlineTestRequest) SetResourceDirectoryAccountId(v int64) *DingTalkOnlineTestRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DingTalkOnlineTestRequest) Validate() error {
	return dara.Validate(s)
}
