// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLogShipperRegionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListLogShipperRegionsRequest
	GetResourceDirectoryAccountId() *int64
}

type ListLogShipperRegionsRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListLogShipperRegionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLogShipperRegionsRequest) GoString() string {
	return s.String()
}

func (s *ListLogShipperRegionsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListLogShipperRegionsRequest) SetResourceDirectoryAccountId(v int64) *ListLogShipperRegionsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListLogShipperRegionsRequest) Validate() error {
	return dara.Validate(s)
}
