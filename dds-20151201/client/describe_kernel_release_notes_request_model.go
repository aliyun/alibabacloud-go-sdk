// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeKernelReleaseNotesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCharacterType(v string) *DescribeKernelReleaseNotesRequest
	GetCharacterType() *string
	SetKernelVersion(v string) *DescribeKernelReleaseNotesRequest
	GetKernelVersion() *string
	SetOwnerAccount(v string) *DescribeKernelReleaseNotesRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DescribeKernelReleaseNotesRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *DescribeKernelReleaseNotesRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DescribeKernelReleaseNotesRequest
	GetResourceOwnerId() *int64
}

type DescribeKernelReleaseNotesRequest struct {
	// The instance type. Set this parameter to "search" to query the minor version information of search nodes. If you do not specify this parameter, the minor version information of regular nodes in the instance is queried.
	//
	// example:
	//
	// search
	CharacterType *string `json:"CharacterType,omitempty" xml:"CharacterType,omitempty"`
	// The minor engine version. Example: **mongodb_20180522_0.4.8**.
	//
	// You can obtain the **Minor Version*	- in the **Specifications*	- section on the **Basic Information*	- page of the instance in the ApsaraDB for MongoDB console.
	//
	// > This parameter is required. The system returns a list of version numbers that are later than the specified version.
	//
	// example:
	//
	// mongodb_20180522_0.4.8
	KernelVersion        *string `json:"KernelVersion,omitempty" xml:"KernelVersion,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s DescribeKernelReleaseNotesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeKernelReleaseNotesRequest) GoString() string {
	return s.String()
}

func (s *DescribeKernelReleaseNotesRequest) GetCharacterType() *string {
	return s.CharacterType
}

func (s *DescribeKernelReleaseNotesRequest) GetKernelVersion() *string {
	return s.KernelVersion
}

func (s *DescribeKernelReleaseNotesRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DescribeKernelReleaseNotesRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DescribeKernelReleaseNotesRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DescribeKernelReleaseNotesRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeKernelReleaseNotesRequest) SetCharacterType(v string) *DescribeKernelReleaseNotesRequest {
	s.CharacterType = &v
	return s
}

func (s *DescribeKernelReleaseNotesRequest) SetKernelVersion(v string) *DescribeKernelReleaseNotesRequest {
	s.KernelVersion = &v
	return s
}

func (s *DescribeKernelReleaseNotesRequest) SetOwnerAccount(v string) *DescribeKernelReleaseNotesRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DescribeKernelReleaseNotesRequest) SetOwnerId(v int64) *DescribeKernelReleaseNotesRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeKernelReleaseNotesRequest) SetResourceOwnerAccount(v string) *DescribeKernelReleaseNotesRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DescribeKernelReleaseNotesRequest) SetResourceOwnerId(v int64) *DescribeKernelReleaseNotesRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeKernelReleaseNotesRequest) Validate() error {
	return dara.Validate(s)
}
