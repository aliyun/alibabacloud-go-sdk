// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackPathSensitiveAssetConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttackPathSensitiveAssetConfigId(v string) *GetAttackPathSensitiveAssetConfigRequest
	GetAttackPathSensitiveAssetConfigId() *string
	SetConfigType(v string) *GetAttackPathSensitiveAssetConfigRequest
	GetConfigType() *string
	SetResourceDirectoryAccountId(v int64) *GetAttackPathSensitiveAssetConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAttackPathSensitiveAssetConfigRequest struct {
	// The ID of the sensitive asset configuration for the attack path.
	//
	// example:
	//
	// apsac-123
	AttackPathSensitiveAssetConfigId *string `json:"AttackPathSensitiveAssetConfigId,omitempty" xml:"AttackPathSensitiveAssetConfigId,omitempty"`
	// The configuration type. Valid values:
	//
	// - asset_instance: asset.
	//
	// This parameter is required.
	//
	// example:
	//
	// asset_instance
	ConfigType *string `json:"ConfigType,omitempty" xml:"ConfigType,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAttackPathSensitiveAssetConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAttackPathSensitiveAssetConfigRequest) GoString() string {
	return s.String()
}

func (s *GetAttackPathSensitiveAssetConfigRequest) GetAttackPathSensitiveAssetConfigId() *string {
	return s.AttackPathSensitiveAssetConfigId
}

func (s *GetAttackPathSensitiveAssetConfigRequest) GetConfigType() *string {
	return s.ConfigType
}

func (s *GetAttackPathSensitiveAssetConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAttackPathSensitiveAssetConfigRequest) SetAttackPathSensitiveAssetConfigId(v string) *GetAttackPathSensitiveAssetConfigRequest {
	s.AttackPathSensitiveAssetConfigId = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigRequest) SetConfigType(v string) *GetAttackPathSensitiveAssetConfigRequest {
	s.ConfigType = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigRequest) SetResourceDirectoryAccountId(v int64) *GetAttackPathSensitiveAssetConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigRequest) Validate() error {
	return dara.Validate(s)
}
