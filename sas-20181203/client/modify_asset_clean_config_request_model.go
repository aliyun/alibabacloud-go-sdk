// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAssetCleanConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetCleanConfigs(v []*ModifyAssetCleanConfigRequestAssetCleanConfigs) *ModifyAssetCleanConfigRequest
	GetAssetCleanConfigs() []*ModifyAssetCleanConfigRequestAssetCleanConfigs
	SetResourceDirectoryAccountId(v int64) *ModifyAssetCleanConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type ModifyAssetCleanConfigRequest struct {
	// The list of asset cleanup configurations.
	AssetCleanConfigs []*ModifyAssetCleanConfigRequestAssetCleanConfigs `json:"AssetCleanConfigs,omitempty" xml:"AssetCleanConfigs,omitempty" type:"Repeated"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ModifyAssetCleanConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAssetCleanConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyAssetCleanConfigRequest) GetAssetCleanConfigs() []*ModifyAssetCleanConfigRequestAssetCleanConfigs {
	return s.AssetCleanConfigs
}

func (s *ModifyAssetCleanConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyAssetCleanConfigRequest) SetAssetCleanConfigs(v []*ModifyAssetCleanConfigRequestAssetCleanConfigs) *ModifyAssetCleanConfigRequest {
	s.AssetCleanConfigs = v
	return s
}

func (s *ModifyAssetCleanConfigRequest) SetResourceDirectoryAccountId(v int64) *ModifyAssetCleanConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyAssetCleanConfigRequest) Validate() error {
	if s.AssetCleanConfigs != nil {
		for _, item := range s.AssetCleanConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyAssetCleanConfigRequestAssetCleanConfigs struct {
	// The number of offline days after which servers outside Alibaba Cloud are automatically cleaned up. Valid values: integers from 1 to 30.
	//
	// example:
	//
	// 7
	CleanDays *int32 `json:"CleanDays,omitempty" xml:"CleanDays,omitempty"`
	// Specifies whether to enable automatic cleanup of offline servers outside Alibaba Cloud. Valid values:
	//
	// - **0**: no
	//
	// - **1**: yes
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The type of server to clean up. Valid values:
	//
	// · **1**: servers outside Alibaba Cloud
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifyAssetCleanConfigRequestAssetCleanConfigs) String() string {
	return dara.Prettify(s)
}

func (s ModifyAssetCleanConfigRequestAssetCleanConfigs) GoString() string {
	return s.String()
}

func (s *ModifyAssetCleanConfigRequestAssetCleanConfigs) GetCleanDays() *int32 {
	return s.CleanDays
}

func (s *ModifyAssetCleanConfigRequestAssetCleanConfigs) GetStatus() *int32 {
	return s.Status
}

func (s *ModifyAssetCleanConfigRequestAssetCleanConfigs) GetType() *int32 {
	return s.Type
}

func (s *ModifyAssetCleanConfigRequestAssetCleanConfigs) SetCleanDays(v int32) *ModifyAssetCleanConfigRequestAssetCleanConfigs {
	s.CleanDays = &v
	return s
}

func (s *ModifyAssetCleanConfigRequestAssetCleanConfigs) SetStatus(v int32) *ModifyAssetCleanConfigRequestAssetCleanConfigs {
	s.Status = &v
	return s
}

func (s *ModifyAssetCleanConfigRequestAssetCleanConfigs) SetType(v int32) *ModifyAssetCleanConfigRequestAssetCleanConfigs {
	s.Type = &v
	return s
}

func (s *ModifyAssetCleanConfigRequestAssetCleanConfigs) Validate() error {
	return dara.Validate(s)
}
