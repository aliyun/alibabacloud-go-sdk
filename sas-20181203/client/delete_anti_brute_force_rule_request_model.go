// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAntiBruteForceRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIds(v []*int64) *DeleteAntiBruteForceRuleRequest
	GetIds() []*int64
	SetResourceDirectoryAccountId(v int64) *DeleteAntiBruteForceRuleRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteAntiBruteForceRuleRequest struct {
	// The IDs of the rules against brute-force attacks to delete.
	//
	// This parameter is required.
	Ids []*int64 `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteAntiBruteForceRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAntiBruteForceRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteAntiBruteForceRuleRequest) GetIds() []*int64 {
	return s.Ids
}

func (s *DeleteAntiBruteForceRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteAntiBruteForceRuleRequest) SetIds(v []*int64) *DeleteAntiBruteForceRuleRequest {
	s.Ids = v
	return s
}

func (s *DeleteAntiBruteForceRuleRequest) SetResourceDirectoryAccountId(v int64) *DeleteAntiBruteForceRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteAntiBruteForceRuleRequest) Validate() error {
	return dara.Validate(s)
}
