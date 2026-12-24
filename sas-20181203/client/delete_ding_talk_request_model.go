// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDingTalkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIds(v string) *DeleteDingTalkRequest
	GetIds() *string
	SetResourceDirectoryAccountId(v int64) *DeleteDingTalkRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteDingTalkRequest struct {
	// The IDs of the notifications. Separate multiple IDs with commas (,). You can call the [DescribeDingTalk](~~DescribeDingTalk~~) operation to query the IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2170,256
	Ids *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteDingTalkRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDingTalkRequest) GoString() string {
	return s.String()
}

func (s *DeleteDingTalkRequest) GetIds() *string {
	return s.Ids
}

func (s *DeleteDingTalkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteDingTalkRequest) SetIds(v string) *DeleteDingTalkRequest {
	s.Ids = &v
	return s
}

func (s *DeleteDingTalkRequest) SetResourceDirectoryAccountId(v int64) *DeleteDingTalkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteDingTalkRequest) Validate() error {
	return dara.Validate(s)
}
