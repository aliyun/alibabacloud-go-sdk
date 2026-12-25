// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUniBackupPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPolicyId(v int64) *DeleteUniBackupPolicyRequest
	GetPolicyId() *int64
	SetPolicyIds(v string) *DeleteUniBackupPolicyRequest
	GetPolicyIds() *string
	SetResourceDirectoryAccountId(v int64) *DeleteUniBackupPolicyRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteUniBackupPolicyRequest struct {
	// The ID of the database anti-ransomware backup policy. You can call the [DescribeUniBackupPolicies](~~DescribeUniBackupPolicies~~) operation to query the value of this parameter. This parameter and the **PolicyIds*	- parameter cannot both be empty.
	//
	// example:
	//
	// 123
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The IDs of the database anti-ransomware backup policies. You can call the [DescribeUniBackupPolicies](~~DescribeUniBackupPolicies~~) operation to query the value of this parameter. This parameter and the **PolicyId*	- parameter cannot both be empty.
	//
	// example:
	//
	// 123,124
	PolicyIds *string `json:"PolicyIds,omitempty" xml:"PolicyIds,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteUniBackupPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteUniBackupPolicyRequest) GoString() string {
	return s.String()
}

func (s *DeleteUniBackupPolicyRequest) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *DeleteUniBackupPolicyRequest) GetPolicyIds() *string {
	return s.PolicyIds
}

func (s *DeleteUniBackupPolicyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteUniBackupPolicyRequest) SetPolicyId(v int64) *DeleteUniBackupPolicyRequest {
	s.PolicyId = &v
	return s
}

func (s *DeleteUniBackupPolicyRequest) SetPolicyIds(v string) *DeleteUniBackupPolicyRequest {
	s.PolicyIds = &v
	return s
}

func (s *DeleteUniBackupPolicyRequest) SetResourceDirectoryAccountId(v int64) *DeleteUniBackupPolicyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteUniBackupPolicyRequest) Validate() error {
	return dara.Validate(s)
}
