// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteImageEventOperationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DeleteImageEventOperationRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *DeleteImageEventOperationRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteImageEventOperationRequest struct {
	// The primary key of the alert handling rule.
	//
	// example:
	//
	// 1404656
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteImageEventOperationRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteImageEventOperationRequest) GoString() string {
	return s.String()
}

func (s *DeleteImageEventOperationRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteImageEventOperationRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteImageEventOperationRequest) SetId(v int64) *DeleteImageEventOperationRequest {
	s.Id = &v
	return s
}

func (s *DeleteImageEventOperationRequest) SetResourceDirectoryAccountId(v int64) *DeleteImageEventOperationRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteImageEventOperationRequest) Validate() error {
	return dara.Validate(s)
}
