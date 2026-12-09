// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCheckConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigId(v string) *DeleteCheckConfigRequest
	GetConfigId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteCheckConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteCheckConfigRequest struct {
	// The policy ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 22222f91-57af-4907-87f1-f9046da****
	ConfigId *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// The ID of the Alibaba Cloud account of the member accounts in the resource folder.
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteCheckConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCheckConfigRequest) GoString() string {
	return s.String()
}

func (s *DeleteCheckConfigRequest) GetConfigId() *string {
	return s.ConfigId
}

func (s *DeleteCheckConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteCheckConfigRequest) SetConfigId(v string) *DeleteCheckConfigRequest {
	s.ConfigId = &v
	return s
}

func (s *DeleteCheckConfigRequest) SetResourceDirectoryAccountId(v int64) *DeleteCheckConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteCheckConfigRequest) Validate() error {
	return dara.Validate(s)
}
