// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCheckItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckIds(v []*int64) *DeleteCheckItemRequest
	GetCheckIds() []*int64
	SetResourceDirectoryAccountId(v int64) *DeleteCheckItemRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteCheckItemRequest struct {
	// The list of check item IDs.
	//
	// This parameter is required.
	CheckIds []*int64 `json:"CheckIds,omitempty" xml:"CheckIds,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteCheckItemRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCheckItemRequest) GoString() string {
	return s.String()
}

func (s *DeleteCheckItemRequest) GetCheckIds() []*int64 {
	return s.CheckIds
}

func (s *DeleteCheckItemRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteCheckItemRequest) SetCheckIds(v []*int64) *DeleteCheckItemRequest {
	s.CheckIds = v
	return s
}

func (s *DeleteCheckItemRequest) SetResourceDirectoryAccountId(v int64) *DeleteCheckItemRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteCheckItemRequest) Validate() error {
	return dara.Validate(s)
}
