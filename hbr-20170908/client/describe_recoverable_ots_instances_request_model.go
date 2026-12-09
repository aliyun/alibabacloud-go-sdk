// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoverableOtsInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCrossAccountRoleName(v string) *DescribeRecoverableOtsInstancesRequest
	GetCrossAccountRoleName() *string
	SetCrossAccountType(v string) *DescribeRecoverableOtsInstancesRequest
	GetCrossAccountType() *string
	SetCrossAccountUserId(v int64) *DescribeRecoverableOtsInstancesRequest
	GetCrossAccountUserId() *int64
}

type DescribeRecoverableOtsInstancesRequest struct {
	// The name of the RAM role created for the source account for cross-account backup.
	//
	// example:
	//
	// hbrcrossrole
	CrossAccountRoleName *string `json:"CrossAccountRoleName,omitempty" xml:"CrossAccountRoleName,omitempty"`
	// The cross-account backup type. Valid values:
	//
	// - SELF_ACCOUNT: Same-account backup.
	//
	// - CROSS_ACCOUNT: Cross-account backup.
	//
	// example:
	//
	// CROSS_ACCOUNT
	CrossAccountType *string `json:"CrossAccountType,omitempty" xml:"CrossAccountType,omitempty"`
	// The Alibaba Cloud UID of the source account used for cross-account backup.
	//
	// example:
	//
	// 1440155109798732
	CrossAccountUserId *int64 `json:"CrossAccountUserId,omitempty" xml:"CrossAccountUserId,omitempty"`
}

func (s DescribeRecoverableOtsInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoverableOtsInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeRecoverableOtsInstancesRequest) GetCrossAccountRoleName() *string {
	return s.CrossAccountRoleName
}

func (s *DescribeRecoverableOtsInstancesRequest) GetCrossAccountType() *string {
	return s.CrossAccountType
}

func (s *DescribeRecoverableOtsInstancesRequest) GetCrossAccountUserId() *int64 {
	return s.CrossAccountUserId
}

func (s *DescribeRecoverableOtsInstancesRequest) SetCrossAccountRoleName(v string) *DescribeRecoverableOtsInstancesRequest {
	s.CrossAccountRoleName = &v
	return s
}

func (s *DescribeRecoverableOtsInstancesRequest) SetCrossAccountType(v string) *DescribeRecoverableOtsInstancesRequest {
	s.CrossAccountType = &v
	return s
}

func (s *DescribeRecoverableOtsInstancesRequest) SetCrossAccountUserId(v int64) *DescribeRecoverableOtsInstancesRequest {
	s.CrossAccountUserId = &v
	return s
}

func (s *DescribeRecoverableOtsInstancesRequest) Validate() error {
	return dara.Validate(s)
}
