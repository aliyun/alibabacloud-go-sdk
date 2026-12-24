// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCheckInstanceResultWhiteListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckId(v int64) *RemoveCheckInstanceResultWhiteListRequest
	GetCheckId() *int64
	SetInstanceIds(v []*string) *RemoveCheckInstanceResultWhiteListRequest
	GetInstanceIds() []*string
	SetResourceDirectoryAccountId(v int64) *RemoveCheckInstanceResultWhiteListRequest
	GetResourceDirectoryAccountId() *int64
}

type RemoveCheckInstanceResultWhiteListRequest struct {
	// The ID of the check item.
	//
	// example:
	//
	// 11
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The instance IDs to query. Separate multiple instance IDs with commas (,).
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s RemoveCheckInstanceResultWhiteListRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveCheckInstanceResultWhiteListRequest) GoString() string {
	return s.String()
}

func (s *RemoveCheckInstanceResultWhiteListRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *RemoveCheckInstanceResultWhiteListRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *RemoveCheckInstanceResultWhiteListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RemoveCheckInstanceResultWhiteListRequest) SetCheckId(v int64) *RemoveCheckInstanceResultWhiteListRequest {
	s.CheckId = &v
	return s
}

func (s *RemoveCheckInstanceResultWhiteListRequest) SetInstanceIds(v []*string) *RemoveCheckInstanceResultWhiteListRequest {
	s.InstanceIds = v
	return s
}

func (s *RemoveCheckInstanceResultWhiteListRequest) SetResourceDirectoryAccountId(v int64) *RemoveCheckInstanceResultWhiteListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RemoveCheckInstanceResultWhiteListRequest) Validate() error {
	return dara.Validate(s)
}
