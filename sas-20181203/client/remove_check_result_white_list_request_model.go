// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCheckResultWhiteListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckGroupId(v string) *RemoveCheckResultWhiteListRequest
	GetCheckGroupId() *string
	SetCheckIds(v []*int64) *RemoveCheckResultWhiteListRequest
	GetCheckIds() []*int64
	SetInstanceIds(v []*string) *RemoveCheckResultWhiteListRequest
	GetInstanceIds() []*string
	SetResourceDirectoryAccountId(v int64) *RemoveCheckResultWhiteListRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleId(v int64) *RemoveCheckResultWhiteListRequest
	GetRuleId() *int64
	SetType(v string) *RemoveCheckResultWhiteListRequest
	GetType() *string
}

type RemoveCheckResultWhiteListRequest struct {
	// **[Deprecated]**
	//
	// example:
	//
	// Deprecated
	CheckGroupId *string `json:"CheckGroupId,omitempty" xml:"CheckGroupId,omitempty"`
	// The list of check item IDs.
	CheckIds []*int64 `json:"CheckIds,omitempty" xml:"CheckIds,omitempty" type:"Repeated"`
	// The instance ID set of the cloud service instances to be authenticated.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the whitelist rule.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the whitelist rule ID.
	//
	// example:
	//
	// 22
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// Deprecated
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s RemoveCheckResultWhiteListRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveCheckResultWhiteListRequest) GoString() string {
	return s.String()
}

func (s *RemoveCheckResultWhiteListRequest) GetCheckGroupId() *string {
	return s.CheckGroupId
}

func (s *RemoveCheckResultWhiteListRequest) GetCheckIds() []*int64 {
	return s.CheckIds
}

func (s *RemoveCheckResultWhiteListRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *RemoveCheckResultWhiteListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RemoveCheckResultWhiteListRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *RemoveCheckResultWhiteListRequest) GetType() *string {
	return s.Type
}

func (s *RemoveCheckResultWhiteListRequest) SetCheckGroupId(v string) *RemoveCheckResultWhiteListRequest {
	s.CheckGroupId = &v
	return s
}

func (s *RemoveCheckResultWhiteListRequest) SetCheckIds(v []*int64) *RemoveCheckResultWhiteListRequest {
	s.CheckIds = v
	return s
}

func (s *RemoveCheckResultWhiteListRequest) SetInstanceIds(v []*string) *RemoveCheckResultWhiteListRequest {
	s.InstanceIds = v
	return s
}

func (s *RemoveCheckResultWhiteListRequest) SetResourceDirectoryAccountId(v int64) *RemoveCheckResultWhiteListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RemoveCheckResultWhiteListRequest) SetRuleId(v int64) *RemoveCheckResultWhiteListRequest {
	s.RuleId = &v
	return s
}

func (s *RemoveCheckResultWhiteListRequest) SetType(v string) *RemoveCheckResultWhiteListRequest {
	s.Type = &v
	return s
}

func (s *RemoveCheckResultWhiteListRequest) Validate() error {
	return dara.Validate(s)
}
