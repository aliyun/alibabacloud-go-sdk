// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeResourcePackageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEffectiveDate(v string) *UpgradeResourcePackageRequest
	GetEffectiveDate() *string
	SetInstanceId(v string) *UpgradeResourcePackageRequest
	GetInstanceId() *string
	SetOwnerId(v int64) *UpgradeResourcePackageRequest
	GetOwnerId() *int64
	SetSpecification(v string) *UpgradeResourcePackageRequest
	GetSpecification() *string
}

type UpgradeResourcePackageRequest struct {
	// The effective period of the resource plan. If you do not specify this parameter, the resource plan takes effect in the next epoch by default.
	//
	// The date format follows the ISO 8601 standard and must be in UTC. Format: yyyy-MM-ddTHH:mm:ssZ.
	//
	// example:
	//
	// 2020-02-02T12:00:00Z
	EffectiveDate *string `json:"EffectiveDate,omitempty" xml:"EffectiveDate,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// OSSBAG-cn-0xl*****x002
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	OwnerId    *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The upgraded specification of the resource plan.
	//
	// example:
	//
	// 51200
	Specification *string `json:"Specification,omitempty" xml:"Specification,omitempty"`
}

func (s UpgradeResourcePackageRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeResourcePackageRequest) GoString() string {
	return s.String()
}

func (s *UpgradeResourcePackageRequest) GetEffectiveDate() *string {
	return s.EffectiveDate
}

func (s *UpgradeResourcePackageRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpgradeResourcePackageRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpgradeResourcePackageRequest) GetSpecification() *string {
	return s.Specification
}

func (s *UpgradeResourcePackageRequest) SetEffectiveDate(v string) *UpgradeResourcePackageRequest {
	s.EffectiveDate = &v
	return s
}

func (s *UpgradeResourcePackageRequest) SetInstanceId(v string) *UpgradeResourcePackageRequest {
	s.InstanceId = &v
	return s
}

func (s *UpgradeResourcePackageRequest) SetOwnerId(v int64) *UpgradeResourcePackageRequest {
	s.OwnerId = &v
	return s
}

func (s *UpgradeResourcePackageRequest) SetSpecification(v string) *UpgradeResourcePackageRequest {
	s.Specification = &v
	return s
}

func (s *UpgradeResourcePackageRequest) Validate() error {
	return dara.Validate(s)
}
