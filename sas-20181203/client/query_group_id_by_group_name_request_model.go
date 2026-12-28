// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryGroupIdByGroupNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupName(v string) *QueryGroupIdByGroupNameRequest
	GetGroupName() *string
	SetResourceDirectoryAccountId(v int64) *QueryGroupIdByGroupNameRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *QueryGroupIdByGroupNameRequest
	GetSourceIp() *string
}

type QueryGroupIdByGroupNameRequest struct {
	// The name of the group to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// TestGroupName
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 10.12.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s QueryGroupIdByGroupNameRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryGroupIdByGroupNameRequest) GoString() string {
	return s.String()
}

func (s *QueryGroupIdByGroupNameRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *QueryGroupIdByGroupNameRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *QueryGroupIdByGroupNameRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *QueryGroupIdByGroupNameRequest) SetGroupName(v string) *QueryGroupIdByGroupNameRequest {
	s.GroupName = &v
	return s
}

func (s *QueryGroupIdByGroupNameRequest) SetResourceDirectoryAccountId(v int64) *QueryGroupIdByGroupNameRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *QueryGroupIdByGroupNameRequest) SetSourceIp(v string) *QueryGroupIdByGroupNameRequest {
	s.SourceIp = &v
	return s
}

func (s *QueryGroupIdByGroupNameRequest) Validate() error {
	return dara.Validate(s)
}
