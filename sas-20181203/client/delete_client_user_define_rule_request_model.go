// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteClientUserDefineRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIdList(v []*int64) *DeleteClientUserDefineRuleRequest
	GetIdList() []*int64
	SetResourceDirectoryAccountId(v int64) *DeleteClientUserDefineRuleRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteClientUserDefineRuleRequest struct {
	// The IDs of the user-defined rules to delete.
	//
	// This parameter is required.
	IdList []*int64 `json:"IdList,omitempty" xml:"IdList,omitempty" type:"Repeated"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteClientUserDefineRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteClientUserDefineRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteClientUserDefineRuleRequest) GetIdList() []*int64 {
	return s.IdList
}

func (s *DeleteClientUserDefineRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteClientUserDefineRuleRequest) SetIdList(v []*int64) *DeleteClientUserDefineRuleRequest {
	s.IdList = v
	return s
}

func (s *DeleteClientUserDefineRuleRequest) SetResourceDirectoryAccountId(v int64) *DeleteClientUserDefineRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteClientUserDefineRuleRequest) Validate() error {
	return dara.Validate(s)
}
