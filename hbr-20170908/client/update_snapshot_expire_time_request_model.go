// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSnapshotExpireTimeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpireTime(v int64) *UpdateSnapshotExpireTimeRequest
	GetExpireTime() *int64
	SetSnapshotId(v string) *UpdateSnapshotExpireTimeRequest
	GetSnapshotId() *string
	SetSourceType(v string) *UpdateSnapshotExpireTimeRequest
	GetSourceType() *string
	SetVaultId(v string) *UpdateSnapshotExpireTimeRequest
	GetVaultId() *string
}

type UpdateSnapshotExpireTimeRequest struct {
	// The updated expiration time of the backup point. The value is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1640334062
	ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The ID of the backup point.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-*********************
	SnapshotId *string `json:"SnapshotId,omitempty" xml:"SnapshotId,omitempty"`
	// The data source type. The supported data source types are listed in the valid values.
	//
	// This parameter is required.
	//
	// example:
	//
	// NAS
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The ID of the backup vault.
	//
	// This parameter is required.
	//
	// example:
	//
	// v-000au6bq******mpu
	VaultId *string `json:"VaultId,omitempty" xml:"VaultId,omitempty"`
}

func (s UpdateSnapshotExpireTimeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSnapshotExpireTimeRequest) GoString() string {
	return s.String()
}

func (s *UpdateSnapshotExpireTimeRequest) GetExpireTime() *int64 {
	return s.ExpireTime
}

func (s *UpdateSnapshotExpireTimeRequest) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *UpdateSnapshotExpireTimeRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *UpdateSnapshotExpireTimeRequest) GetVaultId() *string {
	return s.VaultId
}

func (s *UpdateSnapshotExpireTimeRequest) SetExpireTime(v int64) *UpdateSnapshotExpireTimeRequest {
	s.ExpireTime = &v
	return s
}

func (s *UpdateSnapshotExpireTimeRequest) SetSnapshotId(v string) *UpdateSnapshotExpireTimeRequest {
	s.SnapshotId = &v
	return s
}

func (s *UpdateSnapshotExpireTimeRequest) SetSourceType(v string) *UpdateSnapshotExpireTimeRequest {
	s.SourceType = &v
	return s
}

func (s *UpdateSnapshotExpireTimeRequest) SetVaultId(v string) *UpdateSnapshotExpireTimeRequest {
	s.VaultId = &v
	return s
}

func (s *UpdateSnapshotExpireTimeRequest) Validate() error {
	return dara.Validate(s)
}
