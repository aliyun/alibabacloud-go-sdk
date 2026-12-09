// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVaultsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeVaultsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeVaultsRequest
	GetPageSize() *int32
	SetReplication(v bool) *DescribeVaultsRequest
	GetReplication() *bool
	SetResourceGroupId(v string) *DescribeVaultsRequest
	GetResourceGroupId() *string
	SetStatus(v string) *DescribeVaultsRequest
	GetStatus() *string
	SetTag(v []*DescribeVaultsRequestTag) *DescribeVaultsRequest
	GetTag() []*DescribeVaultsRequestTag
	SetVaultId(v string) *DescribeVaultsRequest
	GetVaultId() *string
	SetVaultName(v string) *DescribeVaultsRequest
	GetVaultName() *string
	SetVaultOwnerId(v int64) *DescribeVaultsRequest
	GetVaultOwnerId() *int64
	SetVaultRegionId(v string) *DescribeVaultsRequest
	GetVaultRegionId() *string
	SetVaultType(v string) *DescribeVaultsRequest
	GetVaultType() *string
}

type DescribeVaultsRequest struct {
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 99. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies whether to query replication target vaults.
	//
	// example:
	//
	// true
	Replication *bool `json:"Replication,omitempty" xml:"Replication,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-*********************
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The status of the backup vault. Valid values:
	//
	// - **UNKNOWN**: Unknown.
	//
	// - **INITIALIZING**: Initializing.
	//
	// - **CREATED**: Created.
	//
	// - **ERROR**: Error.
	//
	// example:
	//
	// CREATED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tags. You can specify up to 20 tags.
	//
	// example:
	//
	// 6a745bceffb042959b3b5206d6f12ad1
	Tag []*DescribeVaultsRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The ID of the backup vault.
	//
	// example:
	//
	// v-*********************
	VaultId *string `json:"VaultId,omitempty" xml:"VaultId,omitempty"`
	// The name of the backup vault. The name must be 1 to 64 characters in length.
	//
	// example:
	//
	// vaultname
	VaultName *string `json:"VaultName,omitempty" xml:"VaultName,omitempty"`
	// The ID of the Alibaba Cloud account to which the backup vault belongs.
	//
	// example:
	//
	// 144******732
	VaultOwnerId *int64 `json:"VaultOwnerId,omitempty" xml:"VaultOwnerId,omitempty"`
	// The ID of the region where the backup vault resides.
	//
	// example:
	//
	// cn-shanghai
	VaultRegionId *string `json:"VaultRegionId,omitempty" xml:"VaultRegionId,omitempty"`
	// The type of the backup vault. Valid values:
	//
	// - **STANDARD**: standard vault, which can be used for ECS File Backup Standard Edition, OSS backup, and NAS backup.
	//
	// - **OTS_BACKUP**: Tablestore vault, which can only be used for Tablestore backup. Tablestore requires this type of vault.
	//
	// example:
	//
	// STANDARD
	VaultType *string `json:"VaultType,omitempty" xml:"VaultType,omitempty"`
}

func (s DescribeVaultsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVaultsRequest) GoString() string {
	return s.String()
}

func (s *DescribeVaultsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeVaultsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeVaultsRequest) GetReplication() *bool {
	return s.Replication
}

func (s *DescribeVaultsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeVaultsRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeVaultsRequest) GetTag() []*DescribeVaultsRequestTag {
	return s.Tag
}

func (s *DescribeVaultsRequest) GetVaultId() *string {
	return s.VaultId
}

func (s *DescribeVaultsRequest) GetVaultName() *string {
	return s.VaultName
}

func (s *DescribeVaultsRequest) GetVaultOwnerId() *int64 {
	return s.VaultOwnerId
}

func (s *DescribeVaultsRequest) GetVaultRegionId() *string {
	return s.VaultRegionId
}

func (s *DescribeVaultsRequest) GetVaultType() *string {
	return s.VaultType
}

func (s *DescribeVaultsRequest) SetPageNumber(v int32) *DescribeVaultsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeVaultsRequest) SetPageSize(v int32) *DescribeVaultsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeVaultsRequest) SetReplication(v bool) *DescribeVaultsRequest {
	s.Replication = &v
	return s
}

func (s *DescribeVaultsRequest) SetResourceGroupId(v string) *DescribeVaultsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeVaultsRequest) SetStatus(v string) *DescribeVaultsRequest {
	s.Status = &v
	return s
}

func (s *DescribeVaultsRequest) SetTag(v []*DescribeVaultsRequestTag) *DescribeVaultsRequest {
	s.Tag = v
	return s
}

func (s *DescribeVaultsRequest) SetVaultId(v string) *DescribeVaultsRequest {
	s.VaultId = &v
	return s
}

func (s *DescribeVaultsRequest) SetVaultName(v string) *DescribeVaultsRequest {
	s.VaultName = &v
	return s
}

func (s *DescribeVaultsRequest) SetVaultOwnerId(v int64) *DescribeVaultsRequest {
	s.VaultOwnerId = &v
	return s
}

func (s *DescribeVaultsRequest) SetVaultRegionId(v string) *DescribeVaultsRequest {
	s.VaultRegionId = &v
	return s
}

func (s *DescribeVaultsRequest) SetVaultType(v string) *DescribeVaultsRequest {
	s.VaultType = &v
	return s
}

func (s *DescribeVaultsRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeVaultsRequestTag struct {
	// The tag key.
	//
	// example:
	//
	// key1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// value1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeVaultsRequestTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeVaultsRequestTag) GoString() string {
	return s.String()
}

func (s *DescribeVaultsRequestTag) GetKey() *string {
	return s.Key
}

func (s *DescribeVaultsRequestTag) GetValue() *string {
	return s.Value
}

func (s *DescribeVaultsRequestTag) SetKey(v string) *DescribeVaultsRequestTag {
	s.Key = &v
	return s
}

func (s *DescribeVaultsRequestTag) SetValue(v string) *DescribeVaultsRequestTag {
	s.Value = &v
	return s
}

func (s *DescribeVaultsRequestTag) Validate() error {
	return dara.Validate(s)
}
