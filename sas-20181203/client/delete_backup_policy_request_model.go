// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteBackupPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DeleteBackupPolicyRequest
	GetId() *int64
	SetPolicyVersion(v string) *DeleteBackupPolicyRequest
	GetPolicyVersion() *string
	SetResourceDirectoryAccountId(v int64) *DeleteBackupPolicyRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteBackupPolicyRequest struct {
	// The ID of the protection policy to delete.
	//
	// You can call the [DescribeBackupPolicies](~~DescribeBackupPolicies~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The version of the protection policy to delete. You can call the [DescribeBackupPolicies](~~DescribeBackupPolicies~~) operation to query the value. Valid values:
	//
	// - **1.0.0**: The version of the protection policy is 1.0.0.
	//
	// - **2.0.0**: The version of the protection policy is 2.0.0.
	//
	// example:
	//
	// 2.0.0
	PolicyVersion *string `json:"PolicyVersion,omitempty" xml:"PolicyVersion,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteBackupPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteBackupPolicyRequest) GoString() string {
	return s.String()
}

func (s *DeleteBackupPolicyRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteBackupPolicyRequest) GetPolicyVersion() *string {
	return s.PolicyVersion
}

func (s *DeleteBackupPolicyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteBackupPolicyRequest) SetId(v int64) *DeleteBackupPolicyRequest {
	s.Id = &v
	return s
}

func (s *DeleteBackupPolicyRequest) SetPolicyVersion(v string) *DeleteBackupPolicyRequest {
	s.PolicyVersion = &v
	return s
}

func (s *DeleteBackupPolicyRequest) SetResourceDirectoryAccountId(v int64) *DeleteBackupPolicyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteBackupPolicyRequest) Validate() error {
	return dara.Validate(s)
}
