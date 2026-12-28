// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyWebLockRefreshRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ModifyWebLockRefreshRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *ModifyWebLockRefreshRequest
	GetUuid() *string
}

type ModifyWebLockRefreshRequest struct {
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUID of the server for which you want to refresh the web tamper-proofing configuration.
	//
	// > You can call the [DescribeWebLockBindList](~~DescribeWebLockBindList~~) operation to query the list of servers that are configured with web tamper-proofing.
	//
	// This parameter is required. If this parameter is not specified, the service returns an HTTP 500 InternalError.
	//
	// example:
	//
	// 55c0f41b-3093-47a7-8eae-02d3a584****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ModifyWebLockRefreshRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyWebLockRefreshRequest) GoString() string {
	return s.String()
}

func (s *ModifyWebLockRefreshRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyWebLockRefreshRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ModifyWebLockRefreshRequest) SetResourceDirectoryAccountId(v int64) *ModifyWebLockRefreshRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyWebLockRefreshRequest) SetUuid(v string) *ModifyWebLockRefreshRequest {
	s.Uuid = &v
	return s
}

func (s *ModifyWebLockRefreshRequest) Validate() error {
	return dara.Validate(s)
}
