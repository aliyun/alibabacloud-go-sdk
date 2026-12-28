// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v int64) *DeleteGroupRequest
	GetGroupId() *int64
	SetResourceDirectoryAccountId(v int64) *DeleteGroupRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DeleteGroupRequest
	GetSourceIp() *string
}

type DeleteGroupRequest struct {
	// The ID of the server group to delete.
	//
	// > To delete a server group, you must provide the server group ID. You can call the [DescribeAllGroups](~~DescribeAllGroups~~) operation to obtain the ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9454789
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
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
	// 192.172.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DeleteGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGroupRequest) GoString() string {
	return s.String()
}

func (s *DeleteGroupRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *DeleteGroupRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteGroupRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DeleteGroupRequest) SetGroupId(v int64) *DeleteGroupRequest {
	s.GroupId = &v
	return s
}

func (s *DeleteGroupRequest) SetResourceDirectoryAccountId(v int64) *DeleteGroupRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteGroupRequest) SetSourceIp(v string) *DeleteGroupRequest {
	s.SourceIp = &v
	return s
}

func (s *DeleteGroupRequest) Validate() error {
	return dara.Validate(s)
}
