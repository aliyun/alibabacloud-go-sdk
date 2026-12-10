// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDatabaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DeleteDatabaseRequest
	GetClientToken() *string
	SetDBClusterId(v string) *DeleteDatabaseRequest
	GetDBClusterId() *string
	SetDBName(v string) *DeleteDatabaseRequest
	GetDBName() *string
	SetDryRun(v bool) *DeleteDatabaseRequest
	GetDryRun() *bool
	SetOwnerAccount(v string) *DeleteDatabaseRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DeleteDatabaseRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *DeleteDatabaseRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DeleteDatabaseRequest
	GetResourceOwnerId() *int64
}

type DeleteDatabaseRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can generate the token on the client side and ensure that different requests use different values. The token can be up to 64 ASCII characters in length and is case-sensitive.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-*************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The name of the database.
	//
	// This parameter is required.
	//
	// example:
	//
	// testdb
	DBName *string `json:"DBName,omitempty" xml:"DBName,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - true: performs a dry run. The system checks your identity and permissions, and validates the request parameters, the target cluster, and the names of protected system databases. If the dry run succeeds, the system returns the DryRunOperation error code and does not perform actual resource changes or tasks. If the dry run fails, the system returns a corresponding error code, such as InvalidDBName.Malformed. For example, if DryRun is set to true and the checks succeed, the system returns Code=DryRunOperation. If the checks fail, the system returns Code=InvalidDBName.Malformed. A successful dry run does not guarantee that the subsequent actual execution will succeed because the dry run does not cover all quota, dependency, or conflict checks in the actual execution phase.
	//
	// - false: performs the actual execution.
	//
	// Default value: false.
	DryRun               *bool   `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s DeleteDatabaseRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDatabaseRequest) GoString() string {
	return s.String()
}

func (s *DeleteDatabaseRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteDatabaseRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DeleteDatabaseRequest) GetDBName() *string {
	return s.DBName
}

func (s *DeleteDatabaseRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteDatabaseRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DeleteDatabaseRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DeleteDatabaseRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DeleteDatabaseRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DeleteDatabaseRequest) SetClientToken(v string) *DeleteDatabaseRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteDatabaseRequest) SetDBClusterId(v string) *DeleteDatabaseRequest {
	s.DBClusterId = &v
	return s
}

func (s *DeleteDatabaseRequest) SetDBName(v string) *DeleteDatabaseRequest {
	s.DBName = &v
	return s
}

func (s *DeleteDatabaseRequest) SetDryRun(v bool) *DeleteDatabaseRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteDatabaseRequest) SetOwnerAccount(v string) *DeleteDatabaseRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DeleteDatabaseRequest) SetOwnerId(v int64) *DeleteDatabaseRequest {
	s.OwnerId = &v
	return s
}

func (s *DeleteDatabaseRequest) SetResourceOwnerAccount(v string) *DeleteDatabaseRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DeleteDatabaseRequest) SetResourceOwnerId(v int64) *DeleteDatabaseRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DeleteDatabaseRequest) Validate() error {
	return dara.Validate(s)
}
