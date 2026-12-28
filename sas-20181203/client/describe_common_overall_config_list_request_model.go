// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCommonOverallConfigListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeCommonOverallConfigListRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeCommonOverallConfigListRequest
	GetSourceIp() *string
	SetTypeList(v []*string) *DescribeCommonOverallConfigListRequest
	GetTypeList() []*string
}

type DescribeCommonOverallConfigListRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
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
	// 119.136.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The list of configuration types.
	//
	// > A single query supports a maximum of 50 configuration types.
	//
	// This parameter is required.
	TypeList []*string `json:"TypeList,omitempty" xml:"TypeList,omitempty" type:"Repeated"`
}

func (s DescribeCommonOverallConfigListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCommonOverallConfigListRequest) GoString() string {
	return s.String()
}

func (s *DescribeCommonOverallConfigListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCommonOverallConfigListRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeCommonOverallConfigListRequest) GetTypeList() []*string {
	return s.TypeList
}

func (s *DescribeCommonOverallConfigListRequest) SetResourceDirectoryAccountId(v int64) *DescribeCommonOverallConfigListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCommonOverallConfigListRequest) SetSourceIp(v string) *DescribeCommonOverallConfigListRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeCommonOverallConfigListRequest) SetTypeList(v []*string) *DescribeCommonOverallConfigListRequest {
	s.TypeList = v
	return s
}

func (s *DescribeCommonOverallConfigListRequest) Validate() error {
	return dara.Validate(s)
}
