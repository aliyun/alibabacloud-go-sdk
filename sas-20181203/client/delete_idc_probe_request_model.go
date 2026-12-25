// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteIdcProbeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DeleteIdcProbeRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *DeleteIdcProbeRequest
	GetUuid() *string
}

type DeleteIdcProbeRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUID of the asset.
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// inet-1234567****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DeleteIdcProbeRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteIdcProbeRequest) GoString() string {
	return s.String()
}

func (s *DeleteIdcProbeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteIdcProbeRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DeleteIdcProbeRequest) SetResourceDirectoryAccountId(v int64) *DeleteIdcProbeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteIdcProbeRequest) SetUuid(v string) *DeleteIdcProbeRequest {
	s.Uuid = &v
	return s
}

func (s *DeleteIdcProbeRequest) Validate() error {
	return dara.Validate(s)
}
