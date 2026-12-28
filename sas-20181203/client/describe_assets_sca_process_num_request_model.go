// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAssetsScaProcessNumRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizType(v string) *DescribeAssetsScaProcessNumRequest
	GetBizType() *string
	SetResourceDirectoryAccountId(v int64) *DescribeAssetsScaProcessNumRequest
	GetResourceDirectoryAccountId() *int64
	SetUuidList(v []*string) *DescribeAssetsScaProcessNumRequest
	GetUuidList() []*string
}

type DescribeAssetsScaProcessNumRequest struct {
	// The type of the application process. Default value: java. Valid values:
	//
	// - **java**: Java processes.
	//
	// - **php**: PHP processes.
	//
	// example:
	//
	// java
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of server UUIDs.
	//
	// This parameter is required.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s DescribeAssetsScaProcessNumRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAssetsScaProcessNumRequest) GoString() string {
	return s.String()
}

func (s *DescribeAssetsScaProcessNumRequest) GetBizType() *string {
	return s.BizType
}

func (s *DescribeAssetsScaProcessNumRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAssetsScaProcessNumRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *DescribeAssetsScaProcessNumRequest) SetBizType(v string) *DescribeAssetsScaProcessNumRequest {
	s.BizType = &v
	return s
}

func (s *DescribeAssetsScaProcessNumRequest) SetResourceDirectoryAccountId(v int64) *DescribeAssetsScaProcessNumRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAssetsScaProcessNumRequest) SetUuidList(v []*string) *DescribeAssetsScaProcessNumRequest {
	s.UuidList = v
	return s
}

func (s *DescribeAssetsScaProcessNumRequest) Validate() error {
	return dara.Validate(s)
}
