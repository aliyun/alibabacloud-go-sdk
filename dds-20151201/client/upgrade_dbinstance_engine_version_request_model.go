// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeDBInstanceEngineVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpgradeDBInstanceEngineVersionRequest
	GetClientToken() *string
	SetDBInstanceId(v string) *UpgradeDBInstanceEngineVersionRequest
	GetDBInstanceId() *string
	SetDryRun(v bool) *UpgradeDBInstanceEngineVersionRequest
	GetDryRun() *bool
	SetEngineVersion(v string) *UpgradeDBInstanceEngineVersionRequest
	GetEngineVersion() *string
	SetOwnerAccount(v string) *UpgradeDBInstanceEngineVersionRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *UpgradeDBInstanceEngineVersionRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *UpgradeDBInstanceEngineVersionRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpgradeDBInstanceEngineVersionRequest
	GetResourceOwnerId() *int64
	SetSwitchMode(v int32) *UpgradeDBInstanceEngineVersionRequest
	GetSwitchMode() *int32
}

type UpgradeDBInstanceEngineVersionRequest struct {
	// The client token that is used to ensure the idempotence of the request and prevent duplicate submissions. You can generate the value of this parameter on the client side. Make sure that the value is unique across different requests and contains a maximum of 64 ASCII characters. The value cannot contain non-ASCII characters.
	//
	// example:
	//
	// qwertyui1234567
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dds-bpxxxxxxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - true: Performs a dry run without actually calling the operation. The system checks items such as request parameters, request format, business limits, and inventory. If the check fails, the corresponding error is returned. If the check succeeds, the DryRunOperation error code is returned.
	//
	// - false (default): Sends a normal request and directly executes the operation after the check succeeds.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The target database version for the upgrade.
	//
	// > The storage engine of the instance imposes constraints on the selection of database versions. For more information, see [MongoDB database version upgrade instructions](https://help.aliyun.com/document_detail/398673.html). You can also call the [DescribeAvailableEngineVersion](https://help.aliyun.com/document_detail/468471.html) operation to query the versions to which the instance can be upgraded.
	//
	// This parameter is required.
	//
	// example:
	//
	// 4.0
	EngineVersion        *string `json:"EngineVersion,omitempty" xml:"EngineVersion,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The upgrade mode for the instance version. Valid values:
	//
	// - 0: Immediate upgrade.
	//
	// - 1: Upgrade within the maintenance window.
	//
	// example:
	//
	// 1
	SwitchMode *int32 `json:"SwitchMode,omitempty" xml:"SwitchMode,omitempty"`
}

func (s UpgradeDBInstanceEngineVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeDBInstanceEngineVersionRequest) GoString() string {
	return s.String()
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetEngineVersion() *string {
	return s.EngineVersion
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpgradeDBInstanceEngineVersionRequest) GetSwitchMode() *int32 {
	return s.SwitchMode
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetClientToken(v string) *UpgradeDBInstanceEngineVersionRequest {
	s.ClientToken = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetDBInstanceId(v string) *UpgradeDBInstanceEngineVersionRequest {
	s.DBInstanceId = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetDryRun(v bool) *UpgradeDBInstanceEngineVersionRequest {
	s.DryRun = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetEngineVersion(v string) *UpgradeDBInstanceEngineVersionRequest {
	s.EngineVersion = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetOwnerAccount(v string) *UpgradeDBInstanceEngineVersionRequest {
	s.OwnerAccount = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetOwnerId(v int64) *UpgradeDBInstanceEngineVersionRequest {
	s.OwnerId = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetResourceOwnerAccount(v string) *UpgradeDBInstanceEngineVersionRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetResourceOwnerId(v int64) *UpgradeDBInstanceEngineVersionRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) SetSwitchMode(v int32) *UpgradeDBInstanceEngineVersionRequest {
	s.SwitchMode = &v
	return s
}

func (s *UpgradeDBInstanceEngineVersionRequest) Validate() error {
	return dara.Validate(s)
}
