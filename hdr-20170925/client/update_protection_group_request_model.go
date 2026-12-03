// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProtectionGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDrStorageSetId(v string) *UpdateProtectionGroupRequest
	GetDrStorageSetId() *string
	SetGroupId(v string) *UpdateProtectionGroupRequest
	GetGroupId() *string
	SetName(v string) *UpdateProtectionGroupRequest
	GetName() *string
	SetProductStorageSetId(v string) *UpdateProtectionGroupRequest
	GetProductStorageSetId() *string
	SetReplicaBandwidth(v int64) *UpdateProtectionGroupRequest
	GetReplicaBandwidth() *int64
	SetRpo(v int64) *UpdateProtectionGroupRequest
	GetRpo() *int64
}

type UpdateProtectionGroupRequest struct {
	// The ID of the storage set at the production site.
	//
	// example:
	//
	// ss-000000000002
	DrStorageSetId *string `json:"DrStorageSetId,omitempty" xml:"DrStorageSetId,omitempty"`
	// The ID of the protection group.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-0006k0i2oc2uokiikou2
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The name of the protection group. The name must be 2 to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// PG-hkg-example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the storage set at the production site.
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
	// The expected recovery point objective (RPO) of the protection group, in seconds. Valid values: 120 to 604800. Default value: 900 for the production site.
	//
	// This parameter is required.
	//
	// example:
	//
	// 900
	Rpo *int64 `json:"Rpo,omitempty" xml:"Rpo,omitempty"`
}

func (s UpdateProtectionGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateProtectionGroupRequest) GoString() string {
	return s.String()
}

func (s *UpdateProtectionGroupRequest) GetDrStorageSetId() *string {
	return s.DrStorageSetId
}

func (s *UpdateProtectionGroupRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *UpdateProtectionGroupRequest) GetName() *string {
	return s.Name
}

func (s *UpdateProtectionGroupRequest) GetProductStorageSetId() *string {
	return s.ProductStorageSetId
}

func (s *UpdateProtectionGroupRequest) GetReplicaBandwidth() *int64 {
	return s.ReplicaBandwidth
}

func (s *UpdateProtectionGroupRequest) GetRpo() *int64 {
	return s.Rpo
}

func (s *UpdateProtectionGroupRequest) SetDrStorageSetId(v string) *UpdateProtectionGroupRequest {
	s.DrStorageSetId = &v
	return s
}

func (s *UpdateProtectionGroupRequest) SetGroupId(v string) *UpdateProtectionGroupRequest {
	s.GroupId = &v
	return s
}

func (s *UpdateProtectionGroupRequest) SetName(v string) *UpdateProtectionGroupRequest {
	s.Name = &v
	return s
}

func (s *UpdateProtectionGroupRequest) SetProductStorageSetId(v string) *UpdateProtectionGroupRequest {
	s.ProductStorageSetId = &v
	return s
}

func (s *UpdateProtectionGroupRequest) SetReplicaBandwidth(v int64) *UpdateProtectionGroupRequest {
	s.ReplicaBandwidth = &v
	return s
}

func (s *UpdateProtectionGroupRequest) SetRpo(v int64) *UpdateProtectionGroupRequest {
	s.Rpo = &v
	return s
}

func (s *UpdateProtectionGroupRequest) Validate() error {
	return dara.Validate(s)
}
