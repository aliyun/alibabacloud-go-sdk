// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddTagWithUuidRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *AddTagWithUuidRequest
	GetResourceDirectoryAccountId() *int64
	SetTagName(v string) *AddTagWithUuidRequest
	GetTagName() *string
	SetUuidList(v string) *AddTagWithUuidRequest
	GetUuidList() *string
}

type AddTagWithUuidRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The tag name.
	//
	// This parameter is required.
	//
	// example:
	//
	// InternetIp
	TagName *string `json:"TagName,omitempty" xml:"TagName,omitempty"`
	// The list of server UUIDs. Separate multiple UUIDs with commas (,).
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// example:
	//
	// 71f5313e-4355-4c59-86d1-557dda7b****,71f5313e-4355-4c59-86d1-557dda7b****
	UuidList *string `json:"UuidList,omitempty" xml:"UuidList,omitempty"`
}

func (s AddTagWithUuidRequest) String() string {
	return dara.Prettify(s)
}

func (s AddTagWithUuidRequest) GoString() string {
	return s.String()
}

func (s *AddTagWithUuidRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddTagWithUuidRequest) GetTagName() *string {
	return s.TagName
}

func (s *AddTagWithUuidRequest) GetUuidList() *string {
	return s.UuidList
}

func (s *AddTagWithUuidRequest) SetResourceDirectoryAccountId(v int64) *AddTagWithUuidRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddTagWithUuidRequest) SetTagName(v string) *AddTagWithUuidRequest {
	s.TagName = &v
	return s
}

func (s *AddTagWithUuidRequest) SetUuidList(v string) *AddTagWithUuidRequest {
	s.UuidList = &v
	return s
}

func (s *AddTagWithUuidRequest) Validate() error {
	return dara.Validate(s)
}
