// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyRefreshProcessInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ModifyRefreshProcessInfoRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *ModifyRefreshProcessInfoRequest
	GetUuid() *string
}

type ModifyRefreshProcessInfoRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUID of the server to refresh.
	//
	// > Call the [DescribeCloudCenterInstances](https://help.aliyun.com/document_detail/141932.html) operation to obtain this parameter.
	//
	// example:
	//
	// 0f3b8f76-90e5-4455-a5aa-23ce30b5****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ModifyRefreshProcessInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyRefreshProcessInfoRequest) GoString() string {
	return s.String()
}

func (s *ModifyRefreshProcessInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyRefreshProcessInfoRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ModifyRefreshProcessInfoRequest) SetResourceDirectoryAccountId(v int64) *ModifyRefreshProcessInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyRefreshProcessInfoRequest) SetUuid(v string) *ModifyRefreshProcessInfoRequest {
	s.Uuid = &v
	return s
}

func (s *ModifyRefreshProcessInfoRequest) Validate() error {
	return dara.Validate(s)
}
