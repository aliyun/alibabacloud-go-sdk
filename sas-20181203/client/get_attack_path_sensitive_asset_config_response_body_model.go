// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackPathSensitiveAssetConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAttackPathSensitiveAssetConfig(v *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) *GetAttackPathSensitiveAssetConfigResponseBody
	GetAttackPathSensitiveAssetConfig() *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig
	SetRequestId(v string) *GetAttackPathSensitiveAssetConfigResponseBody
	GetRequestId() *string
}

type GetAttackPathSensitiveAssetConfigResponseBody struct {
	// The configuration data of sensitive assets in the attack path.
	AttackPathSensitiveAssetConfig *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig `json:"AttackPathSensitiveAssetConfig,omitempty" xml:"AttackPathSensitiveAssetConfig,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 3956048F-9D73-5EDB-834B-4827BB48****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAttackPathSensitiveAssetConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAttackPathSensitiveAssetConfigResponseBody) GoString() string {
	return s.String()
}

func (s *GetAttackPathSensitiveAssetConfigResponseBody) GetAttackPathSensitiveAssetConfig() *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig {
	return s.AttackPathSensitiveAssetConfig
}

func (s *GetAttackPathSensitiveAssetConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAttackPathSensitiveAssetConfigResponseBody) SetAttackPathSensitiveAssetConfig(v *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) *GetAttackPathSensitiveAssetConfigResponseBody {
	s.AttackPathSensitiveAssetConfig = v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBody) SetRequestId(v string) *GetAttackPathSensitiveAssetConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBody) Validate() error {
	if s.AttackPathSensitiveAssetConfig != nil {
		if err := s.AttackPathSensitiveAssetConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig struct {
	// The list of cloud service assets in the attack path.
	AttackPathAssetList []*GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList `json:"AttackPathAssetList,omitempty" xml:"AttackPathAssetList,omitempty" type:"Repeated"`
	// The ID of the sensitive asset setting for the attack path.
	//
	// example:
	//
	// apsac-123
	AttackPathSensitiveAssetConfigId *string `json:"AttackPathSensitiveAssetConfigId,omitempty" xml:"AttackPathSensitiveAssetConfigId,omitempty"`
	// The configuration type. Valid values:
	//
	// - asset_instance: Asset.
	//
	// example:
	//
	// asset_instance
	ConfigType *string `json:"ConfigType,omitempty" xml:"ConfigType,omitempty"`
}

func (s GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) String() string {
	return dara.Prettify(s)
}

func (s GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) GoString() string {
	return s.String()
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) GetAttackPathAssetList() []*GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList {
	return s.AttackPathAssetList
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) GetAttackPathSensitiveAssetConfigId() *string {
	return s.AttackPathSensitiveAssetConfigId
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) GetConfigType() *string {
	return s.ConfigType
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) SetAttackPathAssetList(v []*GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig {
	s.AttackPathAssetList = v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) SetAttackPathSensitiveAssetConfigId(v string) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig {
	s.AttackPathSensitiveAssetConfigId = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) SetConfigType(v string) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig {
	s.ConfigType = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfig) Validate() error {
	if s.AttackPathAssetList != nil {
		for _, item := range s.AttackPathAssetList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList struct {
	// The subtype of the cloud service asset.
	//
	// example:
	//
	// 0
	AssetSubType *int32 `json:"AssetSubType,omitempty" xml:"AssetSubType,omitempty"`
	// The type of the cloud service asset.
	//
	// example:
	//
	// 17
	AssetType *int32 `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// The instance ID of the cloud service asset.
	//
	// example:
	//
	// i-bp174zui735kvf3v****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the cloud service asset instance.
	//
	// example:
	//
	// test
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The region ID of the cloud service asset instance.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The vendor of the cloud service asset.
	//
	// example:
	//
	// 4
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) String() string {
	return dara.Prettify(s)
}

func (s GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) GoString() string {
	return s.String()
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) GetAssetSubType() *int32 {
	return s.AssetSubType
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) GetAssetType() *int32 {
	return s.AssetType
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) GetInstanceName() *string {
	return s.InstanceName
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) GetRegionId() *string {
	return s.RegionId
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) GetVendor() *int32 {
	return s.Vendor
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) SetAssetSubType(v int32) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList {
	s.AssetSubType = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) SetAssetType(v int32) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList {
	s.AssetType = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) SetInstanceId(v string) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList {
	s.InstanceId = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) SetInstanceName(v string) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList {
	s.InstanceName = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) SetRegionId(v string) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList {
	s.RegionId = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) SetVendor(v int32) *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList {
	s.Vendor = &v
	return s
}

func (s *GetAttackPathSensitiveAssetConfigResponseBodyAttackPathSensitiveAssetConfigAttackPathAssetList) Validate() error {
	return dara.Validate(s)
}
