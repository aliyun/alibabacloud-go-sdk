// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTransformDBInstanceToEcsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoPay(v bool) *TransformDBInstanceToEcsRequest
	GetAutoPay() *bool
	SetCouponNo(v string) *TransformDBInstanceToEcsRequest
	GetCouponNo() *string
	SetDBInstanceId(v string) *TransformDBInstanceToEcsRequest
	GetDBInstanceId() *string
	SetDBInstanceStorageType(v string) *TransformDBInstanceToEcsRequest
	GetDBInstanceStorageType() *string
	SetEffectiveTime(v string) *TransformDBInstanceToEcsRequest
	GetEffectiveTime() *string
	SetOrderType(v string) *TransformDBInstanceToEcsRequest
	GetOrderType() *string
	SetStorage(v int32) *TransformDBInstanceToEcsRequest
	GetStorage() *int32
	SetTargetClass(v string) *TransformDBInstanceToEcsRequest
	GetTargetClass() *string
}

type TransformDBInstanceToEcsRequest struct {
	// Specifies whether to enable automatic payment for the order. Valid values:
	//
	// - **true**: Enables automatic payment for the order.
	//
	// - **false**: Requires manual payment for the order.
	//
	// > Default value: **true**.
	//
	// > The migration order for a pay-as-you-go instance is a zero-amount order and automatic payment is always applied. This parameter does not take effect.
	//
	// example:
	//
	// true
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// Specifies whether to use a coupon. Valid values:
	//
	// - **default**: The default coupon.
	//
	// - **youhuiquan_promotion_option_id_for_blank**: No coupon is used.
	//
	// - Other values: A custom coupon.
	//
	// example:
	//
	// youhuiquan_promotion_option_id_for_blank
	CouponNo *string `json:"CouponNo,omitempty" xml:"CouponNo,omitempty"`
	// The ID of the local disk instance to be migrated.
	//
	// This parameter is required.
	//
	// example:
	//
	// dds-2zeb2d64cb46xxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The target cloud disk storage type after migration. Valid values: **cloud_essd1*	- and **cloud_auto**.
	//
	// > If this parameter is not specified, the system automatically selects a value. If instance storage capacity of the original instance is less than 40 GB, the default value is **cloud_essd1**. Otherwise, the default value is **cloud_auto**. If **cloud_auto*	- is selected, instance storage capacity must be at least 40 GB.
	//
	// example:
	//
	// cloud_auto
	DBInstanceStorageType *string `json:"DBInstanceStorageType,omitempty" xml:"DBInstanceStorageType,omitempty"`
	// The effective period of the configuration change. Valid values:
	//
	// - **Immediately**: Default value. Takes effect immediately.
	//
	// - **MaintainTime**: Takes effect during the maintenance window of the instance.
	//
	// - **TimePoint**: Takes effect at a specified point in time.
	//
	// example:
	//
	// Immediately
	EffectiveTime *string `json:"EffectiveTime,omitempty" xml:"EffectiveTime,omitempty"`
	// The type of the configuration change. Valid values:
	//
	// - **UPGRADE**: Upgrades the configuration.
	//
	// - **DOWNGRADE**: Downgrades the configuration.
	//
	// > Only pay-as-you-go instances are supported.
	//
	// > Default value: **UPGRADE**. Cross-architecture migration is processed as an upgrade. Set this parameter to UPGRADE.
	//
	// example:
	//
	// UPGRADE
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// Instance storage capacity of the replica set. Unit: GB.
	//
	// > If this parameter is not specified, instance storage capacity of the original instance remains unchanged. The specified value cannot be less than instance storage capacity of the original instance because downgrades are not supported. If the target storage type is **cloud_auto**, instance storage capacity must be at least 40 GB.
	//
	// example:
	//
	// 20
	Storage *int32 `json:"Storage,omitempty" xml:"Storage,omitempty"`
	// The target instance type for the cloud disk instance after migration. This parameter is required. The value must be a replica set instance type supported by the cloud disk architecture.
	//
	// This parameter is required.
	//
	// example:
	//
	// mdb.shard.2x.2xlarge.d
	TargetClass *string `json:"TargetClass,omitempty" xml:"TargetClass,omitempty"`
}

func (s TransformDBInstanceToEcsRequest) String() string {
	return dara.Prettify(s)
}

func (s TransformDBInstanceToEcsRequest) GoString() string {
	return s.String()
}

func (s *TransformDBInstanceToEcsRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *TransformDBInstanceToEcsRequest) GetCouponNo() *string {
	return s.CouponNo
}

func (s *TransformDBInstanceToEcsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *TransformDBInstanceToEcsRequest) GetDBInstanceStorageType() *string {
	return s.DBInstanceStorageType
}

func (s *TransformDBInstanceToEcsRequest) GetEffectiveTime() *string {
	return s.EffectiveTime
}

func (s *TransformDBInstanceToEcsRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *TransformDBInstanceToEcsRequest) GetStorage() *int32 {
	return s.Storage
}

func (s *TransformDBInstanceToEcsRequest) GetTargetClass() *string {
	return s.TargetClass
}

func (s *TransformDBInstanceToEcsRequest) SetAutoPay(v bool) *TransformDBInstanceToEcsRequest {
	s.AutoPay = &v
	return s
}

func (s *TransformDBInstanceToEcsRequest) SetCouponNo(v string) *TransformDBInstanceToEcsRequest {
	s.CouponNo = &v
	return s
}

func (s *TransformDBInstanceToEcsRequest) SetDBInstanceId(v string) *TransformDBInstanceToEcsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *TransformDBInstanceToEcsRequest) SetDBInstanceStorageType(v string) *TransformDBInstanceToEcsRequest {
	s.DBInstanceStorageType = &v
	return s
}

func (s *TransformDBInstanceToEcsRequest) SetEffectiveTime(v string) *TransformDBInstanceToEcsRequest {
	s.EffectiveTime = &v
	return s
}

func (s *TransformDBInstanceToEcsRequest) SetOrderType(v string) *TransformDBInstanceToEcsRequest {
	s.OrderType = &v
	return s
}

func (s *TransformDBInstanceToEcsRequest) SetStorage(v int32) *TransformDBInstanceToEcsRequest {
	s.Storage = &v
	return s
}

func (s *TransformDBInstanceToEcsRequest) SetTargetClass(v string) *TransformDBInstanceToEcsRequest {
	s.TargetClass = &v
	return s
}

func (s *TransformDBInstanceToEcsRequest) Validate() error {
	return dara.Validate(s)
}
