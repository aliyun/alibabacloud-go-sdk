// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUnknownThreatDetectStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIdList(v []*int64) *DeleteUnknownThreatDetectStrategyRequest
	GetIdList() []*int64
	SetResourceDirectoryAccountId(v int64) *DeleteUnknownThreatDetectStrategyRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteUnknownThreatDetectStrategyRequest struct {
	// The list of policy IDs.
	//
	// example:
	//
	// [123]
	IdList []*int64 `json:"IdList,omitempty" xml:"IdList,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteUnknownThreatDetectStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteUnknownThreatDetectStrategyRequest) GoString() string {
	return s.String()
}

func (s *DeleteUnknownThreatDetectStrategyRequest) GetIdList() []*int64 {
	return s.IdList
}

func (s *DeleteUnknownThreatDetectStrategyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteUnknownThreatDetectStrategyRequest) SetIdList(v []*int64) *DeleteUnknownThreatDetectStrategyRequest {
	s.IdList = v
	return s
}

func (s *DeleteUnknownThreatDetectStrategyRequest) SetResourceDirectoryAccountId(v int64) *DeleteUnknownThreatDetectStrategyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteUnknownThreatDetectStrategyRequest) Validate() error {
	return dara.Validate(s)
}
