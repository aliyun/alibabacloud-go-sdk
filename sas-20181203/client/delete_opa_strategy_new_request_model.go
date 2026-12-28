// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteOpaStrategyNewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DeleteOpaStrategyNewRequest
	GetResourceDirectoryAccountId() *int64
	SetStrategyIds(v []*int64) *DeleteOpaStrategyNewRequest
	GetStrategyIds() []*int64
}

type DeleteOpaStrategyNewRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of policy IDs.
	StrategyIds []*int64 `json:"StrategyIds,omitempty" xml:"StrategyIds,omitempty" type:"Repeated"`
}

func (s DeleteOpaStrategyNewRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteOpaStrategyNewRequest) GoString() string {
	return s.String()
}

func (s *DeleteOpaStrategyNewRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteOpaStrategyNewRequest) GetStrategyIds() []*int64 {
	return s.StrategyIds
}

func (s *DeleteOpaStrategyNewRequest) SetResourceDirectoryAccountId(v int64) *DeleteOpaStrategyNewRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteOpaStrategyNewRequest) SetStrategyIds(v []*int64) *DeleteOpaStrategyNewRequest {
	s.StrategyIds = v
	return s
}

func (s *DeleteOpaStrategyNewRequest) Validate() error {
	return dara.Validate(s)
}
