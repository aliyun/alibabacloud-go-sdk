// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditStoragePriceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssumedStorageGB(v float32) *DescribeAuditStoragePriceRequest
	GetAssumedStorageGB() *float32
	SetCommodityCode(v string) *DescribeAuditStoragePriceRequest
	GetCommodityCode() *string
	SetDBInstanceId(v string) *DescribeAuditStoragePriceRequest
	GetDBInstanceId() *string
	SetEstimateHours(v int32) *DescribeAuditStoragePriceRequest
	GetEstimateHours() *int32
}

type DescribeAuditStoragePriceRequest struct {
	// The assumed storage capacity used for estimation, in GB. 1 GB equals 2^30 bytes. Valid values: 0 to 1000000000, with up to 9 decimal places. If this parameter is not specified, the latest billable usage sample is used. If no sample is available, no estimated amount is returned.
	//
	// example:
	//
	// 1.5
	AssumedStorageGB *float32 `json:"AssumedStorageGB,omitempty" xml:"AssumedStorageGB,omitempty"`
	// The commodity code of the ApsaraDB RDS instance to be purchased. This parameter and DBInstanceId are mutually exclusive. For the China site, supported values include rds, bards, rords, rds_rordspre_public_cn, and rds_serverless_public_cn. For the international site, the corresponding _intl commodities are supported. Use the actual commodity from the buy page. The account site is determined by the gateway identity.
	//
	// example:
	//
	// bards
	CommodityCode *string `json:"CommodityCode,omitempty" xml:"CommodityCode,omitempty"`
	// The ID of the instance. The instance must be an ApsaraDB RDS for MySQL instance that is owned by or authorized for the current caller. The region is determined by the access domain name. Example: rm-example.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The estimation duration, in hours. Valid values: 1 to 8760. Default value: 24. This parameter specifies the estimation interval assuming constant capacity, not the actual billing cycle.
	//
	// example:
	//
	// 720
	EstimateHours *int32 `json:"EstimateHours,omitempty" xml:"EstimateHours,omitempty"`
}

func (s DescribeAuditStoragePriceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditStoragePriceRequest) GoString() string {
	return s.String()
}

func (s *DescribeAuditStoragePriceRequest) GetAssumedStorageGB() *float32 {
	return s.AssumedStorageGB
}

func (s *DescribeAuditStoragePriceRequest) GetCommodityCode() *string {
	return s.CommodityCode
}

func (s *DescribeAuditStoragePriceRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeAuditStoragePriceRequest) GetEstimateHours() *int32 {
	return s.EstimateHours
}

func (s *DescribeAuditStoragePriceRequest) SetAssumedStorageGB(v float32) *DescribeAuditStoragePriceRequest {
	s.AssumedStorageGB = &v
	return s
}

func (s *DescribeAuditStoragePriceRequest) SetCommodityCode(v string) *DescribeAuditStoragePriceRequest {
	s.CommodityCode = &v
	return s
}

func (s *DescribeAuditStoragePriceRequest) SetDBInstanceId(v string) *DescribeAuditStoragePriceRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeAuditStoragePriceRequest) SetEstimateHours(v int32) *DescribeAuditStoragePriceRequest {
	s.EstimateHours = &v
	return s
}

func (s *DescribeAuditStoragePriceRequest) Validate() error {
	return dara.Validate(s)
}
