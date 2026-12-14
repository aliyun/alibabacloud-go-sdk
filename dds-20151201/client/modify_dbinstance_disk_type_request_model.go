// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBInstanceDiskTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoPay(v bool) *ModifyDBInstanceDiskTypeRequest
	GetAutoPay() *bool
	SetAutoRenew(v string) *ModifyDBInstanceDiskTypeRequest
	GetAutoRenew() *string
	SetBusinessInfo(v string) *ModifyDBInstanceDiskTypeRequest
	GetBusinessInfo() *string
	SetClientToken(v string) *ModifyDBInstanceDiskTypeRequest
	GetClientToken() *string
	SetCouponNo(v string) *ModifyDBInstanceDiskTypeRequest
	GetCouponNo() *string
	SetDBInstanceId(v string) *ModifyDBInstanceDiskTypeRequest
	GetDBInstanceId() *string
	SetDbInstanceStorageType(v string) *ModifyDBInstanceDiskTypeRequest
	GetDbInstanceStorageType() *string
	SetDryRun(v bool) *ModifyDBInstanceDiskTypeRequest
	GetDryRun() *bool
	SetExtraParam(v string) *ModifyDBInstanceDiskTypeRequest
	GetExtraParam() *string
	SetOrderType(v string) *ModifyDBInstanceDiskTypeRequest
	GetOrderType() *string
	SetProvisionedIops(v int64) *ModifyDBInstanceDiskTypeRequest
	GetProvisionedIops() *int64
	SetResourceOwnerId(v int64) *ModifyDBInstanceDiskTypeRequest
	GetResourceOwnerId() *int64
}

type ModifyDBInstanceDiskTypeRequest struct {
	// Specifies whether to enable automatic payment. Valid values:
	//
	// - **true**: Automatic payment. Make sure that your account has sufficient balance.
	//
	// <props="china">- **false**: Manual payment in the console. Log on to the ApsaraDB for MongoDB console. In the upper-right corner of the page, choose **Expenses and Costs*	- > **Expenses and Costs**. In the left-side navigation pane, choose **Orders*	- > **My Orders**. On the **Orders*	- tab, find the target order and complete the payment.
	//
	// <props="intl">- **false**: Manual payment in the console. Log on to the ApsaraDB for MongoDB console. In the upper-right corner of the page, choose **Expenses and Costs*	- > **Expenses and Costs**. In the left-side navigation pane, click **Order Management**. On the **Orders*	- page, find the target order and complete the payment.
	//
	// Default value: **true**.
	//
	// example:
	//
	// true
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// Specifies whether to enable auto-renewal. Valid values:
	//
	// - **true**: Enables auto-renewal.
	//
	// - **false**: Disables auto-renewal.
	//
	// Default value: **false**.
	//
	// example:
	//
	// false
	AutoRenew *string `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// The additional parameter for business information.
	//
	// example:
	//
	// {“ActivityId":"000000000"}
	BusinessInfo *string `json:"BusinessInfo,omitempty" xml:"BusinessInfo,omitempty"`
	// The client token that is used to ensure the idempotence of the request and prevent duplicate submissions. You can generate the parameter value on the client side. The value must be unique across different requests and can be up to 64 ASCII characters in length. The value cannot contain non-ASCII characters.
	//
	// example:
	//
	// qwertyui1234567
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The coupon code. Default value: `youhuiquan_promotion_option_id_for_blank`.
	//
	// example:
	//
	// youhuiquan_promotion_option_id_for_blank
	CouponNo *string `json:"CouponNo,omitempty" xml:"CouponNo,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dds-bp1fa5efaa93****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The new disk type. Valid values:
	//
	// - **cloud_auto**: ESSD AutoPL cloud disk.
	//
	// > Prerequisites: The disk space of the instance must be no less than 40 GB before you call this operation. If the disk space is insufficient, call ModifyDBInstanceSpec to expand the disk first.
	//
	// example:
	//
	// cloud_auto
	DbInstanceStorageType *string `json:"DbInstanceStorageType,omitempty" xml:"DbInstanceStorageType,omitempty"`
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - true: Performs a dry run without calling the operation. The system checks the request parameters, request format, business limits, and inventory. If the request fails the check, the corresponding error is returned. If the request passes the check, the DryRunOperation error code is returned.
	//
	// - false (default): Sends a normal request and directly performs the operation after the request passes the check.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The additional parameter.
	//
	// example:
	//
	// async
	ExtraParam *string `json:"ExtraParam,omitempty" xml:"ExtraParam,omitempty"`
	// The configuration change type. Valid values:
	//
	// - **UPGRADE**: Upgrades the configuration.
	//
	// - **DOWNGRADE**: Downgrades the configuration.
	//
	// > This parameter is available only when the billing method of the instance is subscription.
	//
	// example:
	//
	// UPGRADE
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The provisioned performance (IOPS). Valid values: 0 to 50,000.
	//
	// > If DbInstanceStorageType is set to cloud_auto, this parameter is conditionally required and can be set to 0. If this parameter is not provided, the API returns InvalidParameter.
	//
	// example:
	//
	// 1960
	ProvisionedIops *int64 `json:"ProvisionedIops,omitempty" xml:"ProvisionedIops,omitempty"`
	ResourceOwnerId *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s ModifyDBInstanceDiskTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBInstanceDiskTypeRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBInstanceDiskTypeRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *ModifyDBInstanceDiskTypeRequest) GetAutoRenew() *string {
	return s.AutoRenew
}

func (s *ModifyDBInstanceDiskTypeRequest) GetBusinessInfo() *string {
	return s.BusinessInfo
}

func (s *ModifyDBInstanceDiskTypeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDBInstanceDiskTypeRequest) GetCouponNo() *string {
	return s.CouponNo
}

func (s *ModifyDBInstanceDiskTypeRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifyDBInstanceDiskTypeRequest) GetDbInstanceStorageType() *string {
	return s.DbInstanceStorageType
}

func (s *ModifyDBInstanceDiskTypeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyDBInstanceDiskTypeRequest) GetExtraParam() *string {
	return s.ExtraParam
}

func (s *ModifyDBInstanceDiskTypeRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *ModifyDBInstanceDiskTypeRequest) GetProvisionedIops() *int64 {
	return s.ProvisionedIops
}

func (s *ModifyDBInstanceDiskTypeRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyDBInstanceDiskTypeRequest) SetAutoPay(v bool) *ModifyDBInstanceDiskTypeRequest {
	s.AutoPay = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetAutoRenew(v string) *ModifyDBInstanceDiskTypeRequest {
	s.AutoRenew = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetBusinessInfo(v string) *ModifyDBInstanceDiskTypeRequest {
	s.BusinessInfo = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetClientToken(v string) *ModifyDBInstanceDiskTypeRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetCouponNo(v string) *ModifyDBInstanceDiskTypeRequest {
	s.CouponNo = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetDBInstanceId(v string) *ModifyDBInstanceDiskTypeRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetDbInstanceStorageType(v string) *ModifyDBInstanceDiskTypeRequest {
	s.DbInstanceStorageType = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetDryRun(v bool) *ModifyDBInstanceDiskTypeRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetExtraParam(v string) *ModifyDBInstanceDiskTypeRequest {
	s.ExtraParam = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetOrderType(v string) *ModifyDBInstanceDiskTypeRequest {
	s.OrderType = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetProvisionedIops(v int64) *ModifyDBInstanceDiskTypeRequest {
	s.ProvisionedIops = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) SetResourceOwnerId(v int64) *ModifyDBInstanceDiskTypeRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyDBInstanceDiskTypeRequest) Validate() error {
	return dara.Validate(s)
}
