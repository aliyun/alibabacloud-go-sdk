// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInterceptionTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DeleteInterceptionTargetRequest
	GetResourceDirectoryAccountId() *int64
	SetTargetIds(v string) *DeleteInterceptionTargetRequest
	GetTargetIds() *string
}

type DeleteInterceptionTargetRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of IDs of the network objects to be deleted.
	//
	// > You can call the [ListInterceptionTargetPage](~~ListInterceptionTargetPage~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1,11,111
	TargetIds *string `json:"TargetIds,omitempty" xml:"TargetIds,omitempty"`
}

func (s DeleteInterceptionTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteInterceptionTargetRequest) GoString() string {
	return s.String()
}

func (s *DeleteInterceptionTargetRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteInterceptionTargetRequest) GetTargetIds() *string {
	return s.TargetIds
}

func (s *DeleteInterceptionTargetRequest) SetResourceDirectoryAccountId(v int64) *DeleteInterceptionTargetRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteInterceptionTargetRequest) SetTargetIds(v string) *DeleteInterceptionTargetRequest {
	s.TargetIds = &v
	return s
}

func (s *DeleteInterceptionTargetRequest) Validate() error {
	return dara.Validate(s)
}
