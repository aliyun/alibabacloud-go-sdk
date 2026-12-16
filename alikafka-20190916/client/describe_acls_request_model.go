// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAclsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclOperationType(v string) *DescribeAclsRequest
	GetAclOperationType() *string
	SetAclPermissionType(v string) *DescribeAclsRequest
	GetAclPermissionType() *string
	SetAclResourceName(v string) *DescribeAclsRequest
	GetAclResourceName() *string
	SetAclResourcePatternType(v string) *DescribeAclsRequest
	GetAclResourcePatternType() *string
	SetAclResourceType(v string) *DescribeAclsRequest
	GetAclResourceType() *string
	SetHost(v string) *DescribeAclsRequest
	GetHost() *string
	SetInstanceId(v string) *DescribeAclsRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeAclsRequest
	GetRegionId() *string
	SetUsername(v string) *DescribeAclsRequest
	GetUsername() *string
}

type DescribeAclsRequest struct {
	// The operation type. Valid values:
	//
	// - **Write**: write
	//
	// - **Read**: read
	//
	//
	//
	// - **Describe**: read TransactionalId
	//
	//
	//
	// - **IdempotentWrite**: idempotent write to a cluster. This value is not supported for serverless instances. For serverless instances, use IDEMPOTENT_WRITE.
	//
	//
	//
	// - **IDEMPOTENT_WRITE**: idempotent write to a cluster. This value is available only for serverless instances.
	//
	//
	//
	// - **DESCRIBE_CONFIGS**: query configurations. This value is available only for serverless instances.
	//
	// example:
	//
	// Write
	AclOperationType *string `json:"AclOperationType,omitempty" xml:"AclOperationType,omitempty"`
	// The authorization type. Valid values:
	//
	// - DENY: deny
	//
	// - ALLOW: allow
	//
	// > This parameter is supported only for serverless instances.
	//
	// example:
	//
	// DENY
	AclPermissionType *string `json:"AclPermissionType,omitempty" xml:"AclPermissionType,omitempty"`
	// The resource name.
	//
	// - The name of the topic or group.
	//
	// - You can use an asterisk (*) to specify all topics or groups.
	//
	// >
	//
	// > - You can query the authorized resources by using an asterisk (*) only after you grant permissions to all resources.
	//
	// This parameter is required.
	//
	// example:
	//
	// demo
	AclResourceName *string `json:"AclResourceName,omitempty" xml:"AclResourceName,omitempty"`
	// The matching mode. Valid values:
	//
	// - LITERAL: exact match
	//
	// - PREFIXED: prefix match
	//
	// example:
	//
	// LITERAL
	AclResourcePatternType *string `json:"AclResourcePatternType,omitempty" xml:"AclResourcePatternType,omitempty"`
	// The resource type. Valid values:
	//
	// - **Topic**
	//
	// - **Group**
	//
	// - **Cluster**
	//
	// - **TransactionalId**
	//
	// This parameter is required.
	//
	// example:
	//
	// Topic
	AclResourceType *string `json:"AclResourceType,omitempty" xml:"AclResourceType,omitempty"`
	// The source IP address.
	//
	//
	//
	// >- You can specify only a specific IP address or an asterisk (*) to allow all IP addresses. CIDR blocks are not supported.
	//
	// > - This parameter is supported only for serverless instances.
	//
	// example:
	//
	// 127.0.0.1
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// alikafka_pre-cn-v0h1cng****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The username.
	//
	// - You can use an asterisk (*) to specify all users.
	//
	// >
	//
	// > - You can query the authorized users by using an asterisk (*) only after you grant permissions to all users.
	//
	// This parameter is required.
	//
	// example:
	//
	// test12****
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s DescribeAclsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAclsRequest) GoString() string {
	return s.String()
}

func (s *DescribeAclsRequest) GetAclOperationType() *string {
	return s.AclOperationType
}

func (s *DescribeAclsRequest) GetAclPermissionType() *string {
	return s.AclPermissionType
}

func (s *DescribeAclsRequest) GetAclResourceName() *string {
	return s.AclResourceName
}

func (s *DescribeAclsRequest) GetAclResourcePatternType() *string {
	return s.AclResourcePatternType
}

func (s *DescribeAclsRequest) GetAclResourceType() *string {
	return s.AclResourceType
}

func (s *DescribeAclsRequest) GetHost() *string {
	return s.Host
}

func (s *DescribeAclsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeAclsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAclsRequest) GetUsername() *string {
	return s.Username
}

func (s *DescribeAclsRequest) SetAclOperationType(v string) *DescribeAclsRequest {
	s.AclOperationType = &v
	return s
}

func (s *DescribeAclsRequest) SetAclPermissionType(v string) *DescribeAclsRequest {
	s.AclPermissionType = &v
	return s
}

func (s *DescribeAclsRequest) SetAclResourceName(v string) *DescribeAclsRequest {
	s.AclResourceName = &v
	return s
}

func (s *DescribeAclsRequest) SetAclResourcePatternType(v string) *DescribeAclsRequest {
	s.AclResourcePatternType = &v
	return s
}

func (s *DescribeAclsRequest) SetAclResourceType(v string) *DescribeAclsRequest {
	s.AclResourceType = &v
	return s
}

func (s *DescribeAclsRequest) SetHost(v string) *DescribeAclsRequest {
	s.Host = &v
	return s
}

func (s *DescribeAclsRequest) SetInstanceId(v string) *DescribeAclsRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeAclsRequest) SetRegionId(v string) *DescribeAclsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAclsRequest) SetUsername(v string) *DescribeAclsRequest {
	s.Username = &v
	return s
}

func (s *DescribeAclsRequest) Validate() error {
	return dara.Validate(s)
}
