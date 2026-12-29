// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTagWithUuidRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DeleteTagWithUuidRequest
	GetResourceDirectoryAccountId() *int64
	SetTagName(v string) *DeleteTagWithUuidRequest
	GetTagName() *string
	SetUuidList(v string) *DeleteTagWithUuidRequest
	GetUuidList() *string
}

type DeleteTagWithUuidRequest struct {
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the tag.
	//
	// This parameter is required.
	//
	// example:
	//
	// abc
	TagName *string `json:"TagName,omitempty" xml:"TagName,omitempty"`
	// The UUIDs of the servers.
	//
	// > If UuidList is specified, Security Center deletes the tag only from the servers specified in UuidList when you call this operation. If UuidList is left empty, Security Center deletes the tag from all servers.
	//
	// example:
	//
	// 111-xx,aa-bb
	UuidList *string `json:"UuidList,omitempty" xml:"UuidList,omitempty"`
}

func (s DeleteTagWithUuidRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTagWithUuidRequest) GoString() string {
	return s.String()
}

func (s *DeleteTagWithUuidRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteTagWithUuidRequest) GetTagName() *string {
	return s.TagName
}

func (s *DeleteTagWithUuidRequest) GetUuidList() *string {
	return s.UuidList
}

func (s *DeleteTagWithUuidRequest) SetResourceDirectoryAccountId(v int64) *DeleteTagWithUuidRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteTagWithUuidRequest) SetTagName(v string) *DeleteTagWithUuidRequest {
	s.TagName = &v
	return s
}

func (s *DeleteTagWithUuidRequest) SetUuidList(v string) *DeleteTagWithUuidRequest {
	s.UuidList = &v
	return s
}

func (s *DeleteTagWithUuidRequest) Validate() error {
	return dara.Validate(s)
}
