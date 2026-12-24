// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAttackPathSensitiveAssetConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttackPathSensitiveAssetConfigId(v string) *DeleteAttackPathSensitiveAssetConfigRequest
	GetAttackPathSensitiveAssetConfigId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteAttackPathSensitiveAssetConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteAttackPathSensitiveAssetConfigRequest struct {
	// The ID of the attack path sensitive asset setting.
	//
	// > You can call the [GetAttackPathSensitiveAssetConfig](~~GetAttackPathSensitiveAssetConfig~~) operation with ConfigType set to asset_instance to query configured sensitive asset settings and obtain this ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// apsac-123
	AttackPathSensitiveAssetConfigId *string `json:"AttackPathSensitiveAssetConfigId,omitempty" xml:"AttackPathSensitiveAssetConfigId,omitempty"`
	// The ID of the member accounts in the resource directory (folder) (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteAttackPathSensitiveAssetConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAttackPathSensitiveAssetConfigRequest) GoString() string {
	return s.String()
}

func (s *DeleteAttackPathSensitiveAssetConfigRequest) GetAttackPathSensitiveAssetConfigId() *string {
	return s.AttackPathSensitiveAssetConfigId
}

func (s *DeleteAttackPathSensitiveAssetConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteAttackPathSensitiveAssetConfigRequest) SetAttackPathSensitiveAssetConfigId(v string) *DeleteAttackPathSensitiveAssetConfigRequest {
	s.AttackPathSensitiveAssetConfigId = &v
	return s
}

func (s *DeleteAttackPathSensitiveAssetConfigRequest) SetResourceDirectoryAccountId(v int64) *DeleteAttackPathSensitiveAssetConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteAttackPathSensitiveAssetConfigRequest) Validate() error {
	return dara.Validate(s)
}
