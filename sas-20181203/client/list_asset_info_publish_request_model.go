// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetInfoPublishRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *ListAssetInfoPublishRequest
	GetName() *string
	SetResourceDirectoryAccountId(v int64) *ListAssetInfoPublishRequest
	GetResourceDirectoryAccountId() *int64
	SetUuidList(v []*string) *ListAssetInfoPublishRequest
	GetUuidList() []*string
}

type ListAssetInfoPublishRequest struct {
	// The extended field. This field is currently unused.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUIDs of the servers to query.
	//
	// This parameter is required.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s ListAssetInfoPublishRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAssetInfoPublishRequest) GoString() string {
	return s.String()
}

func (s *ListAssetInfoPublishRequest) GetName() *string {
	return s.Name
}

func (s *ListAssetInfoPublishRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAssetInfoPublishRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *ListAssetInfoPublishRequest) SetName(v string) *ListAssetInfoPublishRequest {
	s.Name = &v
	return s
}

func (s *ListAssetInfoPublishRequest) SetResourceDirectoryAccountId(v int64) *ListAssetInfoPublishRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAssetInfoPublishRequest) SetUuidList(v []*string) *ListAssetInfoPublishRequest {
	s.UuidList = v
	return s
}

func (s *ListAssetInfoPublishRequest) Validate() error {
	return dara.Validate(s)
}
