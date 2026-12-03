// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProtectionGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDrStorageSetId(v string) *CreateProtectionGroupRequest
	GetDrStorageSetId() *string
	SetName(v string) *CreateProtectionGroupRequest
	GetName() *string
	SetPrimaryInfrastructureId(v string) *CreateProtectionGroupRequest
	GetPrimaryInfrastructureId() *string
	SetPrimaryZoneId(v string) *CreateProtectionGroupRequest
	GetPrimaryZoneId() *string
	SetProductStorageSetId(v string) *CreateProtectionGroupRequest
	GetProductStorageSetId() *string
	SetReplicaBandwidth(v int64) *CreateProtectionGroupRequest
	GetReplicaBandwidth() *int64
	SetRpo(v int64) *CreateProtectionGroupRequest
	GetRpo() *int64
	SetSecondaryInfrastructureId(v string) *CreateProtectionGroupRequest
	GetSecondaryInfrastructureId() *string
	SetSecondaryZoneId(v string) *CreateProtectionGroupRequest
	GetSecondaryZoneId() *string
	SetSitePairId(v string) *CreateProtectionGroupRequest
	GetSitePairId() *string
}

type CreateProtectionGroupRequest struct {
	// The storage set ID of the disaster recovery site.
	//
	// example:
	//
	// ss-000000000002
	DrStorageSetId *string `json:"DrStorageSetId,omitempty" xml:"DrStorageSetId,omitempty"`
	// The name of the protection group. The name must be 2 to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// PG-hkg-example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The infrastructure ID of the production site. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-000ycsaug4umgcaacgmu
	PrimaryInfrastructureId *string `json:"PrimaryInfrastructureId,omitempty" xml:"PrimaryInfrastructureId,omitempty"`
	// The zone ID of the production site.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hongkong-d
	PrimaryZoneId *string `json:"PrimaryZoneId,omitempty" xml:"PrimaryZoneId,omitempty"`
	// The storage set ID of the production site.
	//
	// example:
	//
	// ss-000000000001
	ProductStorageSetId *string `json:"ProductStorageSetId,omitempty" xml:"ProductStorageSetId,omitempty"`
	// The maximum replication bandwidth, in Mbit/s. Valid values: 80 to 640. The value must be a multiple of 8. Default value: 640.
	//
	// example:
	//
	// 640
	ReplicaBandwidth *int64 `json:"ReplicaBandwidth,omitempty" xml:"ReplicaBandwidth,omitempty"`
	// The desired Recovery Point Objective (RPO) of the protection group, in seconds. Valid values: 120 to 604800. Default value: 900.
	//
	// example:
	//
	// 900
	Rpo *int64 `json:"Rpo,omitempty" xml:"Rpo,omitempty"`
	// The infrastructure ID of the disaster recovery site. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-0005jzh1nb1tnjhhjnt1
	SecondaryInfrastructureId *string `json:"SecondaryInfrastructureId,omitempty" xml:"SecondaryInfrastructureId,omitempty"`
	// The zone ID of the disaster recovery site.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hongkong-c
	SecondaryZoneId *string `json:"SecondaryZoneId,omitempty" xml:"SecondaryZoneId,omitempty"`
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s CreateProtectionGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateProtectionGroupRequest) GoString() string {
	return s.String()
}

func (s *CreateProtectionGroupRequest) GetDrStorageSetId() *string {
	return s.DrStorageSetId
}

func (s *CreateProtectionGroupRequest) GetName() *string {
	return s.Name
}

func (s *CreateProtectionGroupRequest) GetPrimaryInfrastructureId() *string {
	return s.PrimaryInfrastructureId
}

func (s *CreateProtectionGroupRequest) GetPrimaryZoneId() *string {
	return s.PrimaryZoneId
}

func (s *CreateProtectionGroupRequest) GetProductStorageSetId() *string {
	return s.ProductStorageSetId
}

func (s *CreateProtectionGroupRequest) GetReplicaBandwidth() *int64 {
	return s.ReplicaBandwidth
}

func (s *CreateProtectionGroupRequest) GetRpo() *int64 {
	return s.Rpo
}

func (s *CreateProtectionGroupRequest) GetSecondaryInfrastructureId() *string {
	return s.SecondaryInfrastructureId
}

func (s *CreateProtectionGroupRequest) GetSecondaryZoneId() *string {
	return s.SecondaryZoneId
}

func (s *CreateProtectionGroupRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *CreateProtectionGroupRequest) SetDrStorageSetId(v string) *CreateProtectionGroupRequest {
	s.DrStorageSetId = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetName(v string) *CreateProtectionGroupRequest {
	s.Name = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetPrimaryInfrastructureId(v string) *CreateProtectionGroupRequest {
	s.PrimaryInfrastructureId = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetPrimaryZoneId(v string) *CreateProtectionGroupRequest {
	s.PrimaryZoneId = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetProductStorageSetId(v string) *CreateProtectionGroupRequest {
	s.ProductStorageSetId = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetReplicaBandwidth(v int64) *CreateProtectionGroupRequest {
	s.ReplicaBandwidth = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetRpo(v int64) *CreateProtectionGroupRequest {
	s.Rpo = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetSecondaryInfrastructureId(v string) *CreateProtectionGroupRequest {
	s.SecondaryInfrastructureId = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetSecondaryZoneId(v string) *CreateProtectionGroupRequest {
	s.SecondaryZoneId = &v
	return s
}

func (s *CreateProtectionGroupRequest) SetSitePairId(v string) *CreateProtectionGroupRequest {
	s.SitePairId = &v
	return s
}

func (s *CreateProtectionGroupRequest) Validate() error {
	return dara.Validate(s)
}
