// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBClusterDescriptionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyDBClusterDescriptionRequest
	GetClientToken() *string
	SetDBClusterDescription(v string) *ModifyDBClusterDescriptionRequest
	GetDBClusterDescription() *string
	SetDBClusterId(v string) *ModifyDBClusterDescriptionRequest
	GetDBClusterId() *string
	SetDryRun(v bool) *ModifyDBClusterDescriptionRequest
	GetDryRun() *bool
	SetOwnerAccount(v string) *ModifyDBClusterDescriptionRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyDBClusterDescriptionRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *ModifyDBClusterDescriptionRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyDBClusterDescriptionRequest
	GetResourceOwnerId() *int64
}

type ModifyDBClusterDescriptionRequest struct {
	// The client token that is used to ensure the idempotence of the request. The client generates the token to ensure that different requests use different values. The token can be up to 64 ASCII characters in length and is case-sensitive.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The cluster name. The name must meet the following requirements:
	//
	// - It cannot start with `http://` or `https://`.
	//
	// - It must be 2 to 256 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// ClusterDescriptionTest
	DBClusterDescription *string `json:"DBClusterDescription,omitempty" xml:"DBClusterDescription,omitempty"`
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-**************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - true: performs only a dry run without making actual changes. If the dry run succeeds, DryRunOperation is returned. If the dry run fails, the corresponding error code is returned.
	//
	// - false: performs the actual operation. Default value: false.
	DryRun               *bool   `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s ModifyDBClusterDescriptionRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBClusterDescriptionRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBClusterDescriptionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDBClusterDescriptionRequest) GetDBClusterDescription() *string {
	return s.DBClusterDescription
}

func (s *ModifyDBClusterDescriptionRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyDBClusterDescriptionRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyDBClusterDescriptionRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyDBClusterDescriptionRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyDBClusterDescriptionRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyDBClusterDescriptionRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyDBClusterDescriptionRequest) SetClientToken(v string) *ModifyDBClusterDescriptionRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDBClusterDescriptionRequest) SetDBClusterDescription(v string) *ModifyDBClusterDescriptionRequest {
	s.DBClusterDescription = &v
	return s
}

func (s *ModifyDBClusterDescriptionRequest) SetDBClusterId(v string) *ModifyDBClusterDescriptionRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyDBClusterDescriptionRequest) SetDryRun(v bool) *ModifyDBClusterDescriptionRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyDBClusterDescriptionRequest) SetOwnerAccount(v string) *ModifyDBClusterDescriptionRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyDBClusterDescriptionRequest) SetOwnerId(v int64) *ModifyDBClusterDescriptionRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyDBClusterDescriptionRequest) SetResourceOwnerAccount(v string) *ModifyDBClusterDescriptionRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyDBClusterDescriptionRequest) SetResourceOwnerId(v int64) *ModifyDBClusterDescriptionRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyDBClusterDescriptionRequest) Validate() error {
	return dara.Validate(s)
}
