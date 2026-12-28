// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateHybridProxyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProxyUuid(v string) *UpdateHybridProxyRequest
	GetProxyUuid() *string
	SetResourceDirectoryAccountId(v int64) *UpdateHybridProxyRequest
	GetResourceDirectoryAccountId() *int64
}

type UpdateHybridProxyRequest struct {
	// The UUID of the proxy client.
	//
	// This parameter is required.
	//
	// example:
	//
	// inet-proxy-14bbbb37-c4b9-4e86-83bd-137a940a6ec4
	ProxyUuid *string `json:"ProxyUuid,omitempty" xml:"ProxyUuid,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s UpdateHybridProxyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateHybridProxyRequest) GoString() string {
	return s.String()
}

func (s *UpdateHybridProxyRequest) GetProxyUuid() *string {
	return s.ProxyUuid
}

func (s *UpdateHybridProxyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateHybridProxyRequest) SetProxyUuid(v string) *UpdateHybridProxyRequest {
	s.ProxyUuid = &v
	return s
}

func (s *UpdateHybridProxyRequest) SetResourceDirectoryAccountId(v int64) *UpdateHybridProxyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateHybridProxyRequest) Validate() error {
	return dara.Validate(s)
}
