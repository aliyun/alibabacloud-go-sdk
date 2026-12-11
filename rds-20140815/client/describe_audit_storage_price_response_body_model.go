// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditStoragePriceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBillable(v bool) *DescribeAuditStoragePriceResponseBody
	GetBillable() *bool
	SetBillableStorageBytes(v int64) *DescribeAuditStoragePriceResponseBody
	GetBillableStorageBytes() *int64
	SetCurrency(v string) *DescribeAuditStoragePriceResponseBody
	GetCurrency() *string
	SetDBInstanceId(v string) *DescribeAuditStoragePriceResponseBody
	GetDBInstanceId() *string
	SetEstimateHours(v int32) *DescribeAuditStoragePriceResponseBody
	GetEstimateHours() *int32
	SetEstimateSource(v string) *DescribeAuditStoragePriceResponseBody
	GetEstimateSource() *string
	SetEstimatedCost(v string) *DescribeAuditStoragePriceResponseBody
	GetEstimatedCost() *string
	SetEstimatedStorageGB(v string) *DescribeAuditStoragePriceResponseBody
	GetEstimatedStorageGB() *string
	SetHourEndUtc(v int64) *DescribeAuditStoragePriceResponseBody
	GetHourEndUtc() *int64
	SetHourStartUtc(v int64) *DescribeAuditStoragePriceResponseBody
	GetHourStartUtc() *int64
	SetPriceStatus(v string) *DescribeAuditStoragePriceResponseBody
	GetPriceStatus() *string
	SetPriceUnit(v string) *DescribeAuditStoragePriceResponseBody
	GetPriceUnit() *string
	SetRegionId(v string) *DescribeAuditStoragePriceResponseBody
	GetRegionId() *string
	SetRequestId(v string) *DescribeAuditStoragePriceResponseBody
	GetRequestId() *string
	SetSampleFinishedAtUtc(v int64) *DescribeAuditStoragePriceResponseBody
	GetSampleFinishedAtUtc() *int64
	SetSampleStartedAtUtc(v int64) *DescribeAuditStoragePriceResponseBody
	GetSampleStartedAtUtc() *int64
	SetSealedAtUtc(v int64) *DescribeAuditStoragePriceResponseBody
	GetSealedAtUtc() *int64
	SetStorageBytes(v int64) *DescribeAuditStoragePriceResponseBody
	GetStorageBytes() *int64
	SetUnitPrice(v string) *DescribeAuditStoragePriceResponseBody
	GetUnitPrice() *string
	SetUsageStatus(v string) *DescribeAuditStoragePriceResponseBody
	GetUsageStatus() *string
}

type DescribeAuditStoragePriceResponseBody struct {
	// The billing eligibility frozen for the hour to which the sample belongs. This field is returned only when a usage sample exists and does not indicate the current activation status.
	//
	// example:
	//
	// true
	Billable *bool `json:"Billable,omitempty" xml:"Billable,omitempty"`
	// The billable storage bytes in the latest sample. If AssumedStorageGB is not specified, this value is divided by 2^30 to serve as the estimated capacity. This is not a billing amount.
	//
	// example:
	//
	// 1073741824
	BillableStorageBytes *int64 `json:"BillableStorageBytes,omitempty" xml:"BillableStorageBytes,omitempty"`
	// The currency of the catalog price. Valid values: CNY for the Chinese site and USD for the international site. The currency is determined by the site of the calling account and the actual quote, and is not converted based on the browser language.
	//
	// example:
	//
	// CNY
	Currency *string `json:"Currency,omitempty" xml:"Currency,omitempty"`
	// The ID of the queried instance.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The estimation duration for this request, in hours. Default value: 24. Valid values: 1 to 8760.
	//
	// example:
	//
	// 720
	EstimateHours *int32 `json:"EstimateHours,omitempty" xml:"EstimateHours,omitempty"`
	// The source of the estimated capacity. Valid values:
	//
	// - ASSUMED: Uses the AssumedStorageGB value from the request.
	//
	// - LATEST_SAMPLE: Uses the latest billable usage sample.
	//
	// - NONE: No estimated capacity is available, and the cost is not returned.
	//
	// example:
	//
	// ASSUMED
	EstimateSource *string `json:"EstimateSource,omitempty" xml:"EstimateSource,omitempty"`
	// The linear estimated cost when the capacity remains constant, represented as a decimal string. The value is calculated as EstimatedStorageGB × UnitPrice × EstimateHours, and the currency is specified by Currency. This is not a billed or discounted price. This field is omitted if the price is unavailable or no capacity is available.
	//
	// example:
	//
	// 0.27
	EstimatedCost *string `json:"EstimatedCost,omitempty" xml:"EstimatedCost,omitempty"`
	// The capacity used for this estimation, represented as a decimal string, in GB. If EstimateSource is ASSUMED, this is the requested value. If EstimateSource is LATEST_SAMPLE, this is BillableStorageBytes divided by 2^30. This field is omitted if no capacity is available.
	//
	// example:
	//
	// 1.5
	EstimatedStorageGB *string `json:"EstimatedStorageGB,omitempty" xml:"EstimatedStorageGB,omitempty"`
	// The end time of the hour to which the usage belongs. The value is a UTC UNIX timestamp in seconds.
	//
	// example:
	//
	// 1796914800
	HourEndUtc *int64 `json:"HourEndUtc,omitempty" xml:"HourEndUtc,omitempty"`
	// The start time of the hour to which the usage belongs. The value is a UTC UNIX timestamp in seconds.
	//
	// example:
	//
	// 1796911200
	HourStartUtc *int64 `json:"HourStartUtc,omitempty" xml:"HourStartUtc,omitempty"`
	// The price availability status. Valid values:
	//
	// - AVAILABLE: The catalog unit price is retrieved.
	//
	// - UNAVAILABLE: The price is temporarily unavailable. When the value is UNAVAILABLE, the Currency, UnitPrice, PriceUnit, and EstimatedCost fields are omitted, and a zero price is not returned. The retrieved usage fields are still retained.
	//
	// example:
	//
	// AVAILABLE
	PriceStatus *string `json:"PriceStatus,omitempty" xml:"PriceStatus,omitempty"`
	// The unit of the catalog unit price. Valid values: CNY/(GB*hour) and USD/(GB*hour). 1 GB = 2^30 bytes.
	//
	// example:
	//
	// CNY/(GB*hour)
	PriceUnit *string `json:"PriceUnit,omitempty" xml:"PriceUnit,omitempty"`
	// The region where the instance resides. This region is consistent with the RDS endpoint used for the current request.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The actual completion time of the sampling. The value is a UTC UNIX timestamp in seconds.
	//
	// example:
	//
	// 1796915894
	SampleFinishedAtUtc *int64 `json:"SampleFinishedAtUtc,omitempty" xml:"SampleFinishedAtUtc,omitempty"`
	// The actual start time of the sampling. The value is a UTC UNIX timestamp in seconds.
	//
	// example:
	//
	// 1796915892
	SampleStartedAtUtc *int64 `json:"SampleStartedAtUtc,omitempty" xml:"SampleStartedAtUtc,omitempty"`
	// The time when the billing settlement for the hour to which the usage belongs is completed. The value is a UTC UNIX timestamp in seconds.
	//
	// example:
	//
	// 1796915903
	SealedAtUtc *int64 `json:"SealedAtUtc,omitempty" xml:"SealedAtUtc,omitempty"`
	// The total physical storage bytes of all data files in the latest sample. This field is not returned if no sample is available. This is not a cost value.
	//
	// example:
	//
	// 1073741824
	StorageBytes *int64 `json:"StorageBytes,omitempty" xml:"StorageBytes,omitempty"`
	// The catalog unit price for SQL asset storage, represented as a decimal string. For the unit, see PriceUnit. This is not the discounted transaction price.
	//
	// example:
	//
	// 0.00025
	UnitPrice *string `json:"UnitPrice,omitempty" xml:"UnitPrice,omitempty"`
	// The usage sample status. Valid values:
	//
	// - PENDING: No sample has been collected. This does not indicate zero usage.
	//
	// - CURRENT: The latest sample.
	//
	// - STALE: The latest sample has expired.
	//
	// example:
	//
	// CURRENT
	UsageStatus *string `json:"UsageStatus,omitempty" xml:"UsageStatus,omitempty"`
}

func (s DescribeAuditStoragePriceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditStoragePriceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAuditStoragePriceResponseBody) GetBillable() *bool {
	return s.Billable
}

func (s *DescribeAuditStoragePriceResponseBody) GetBillableStorageBytes() *int64 {
	return s.BillableStorageBytes
}

func (s *DescribeAuditStoragePriceResponseBody) GetCurrency() *string {
	return s.Currency
}

func (s *DescribeAuditStoragePriceResponseBody) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeAuditStoragePriceResponseBody) GetEstimateHours() *int32 {
	return s.EstimateHours
}

func (s *DescribeAuditStoragePriceResponseBody) GetEstimateSource() *string {
	return s.EstimateSource
}

func (s *DescribeAuditStoragePriceResponseBody) GetEstimatedCost() *string {
	return s.EstimatedCost
}

func (s *DescribeAuditStoragePriceResponseBody) GetEstimatedStorageGB() *string {
	return s.EstimatedStorageGB
}

func (s *DescribeAuditStoragePriceResponseBody) GetHourEndUtc() *int64 {
	return s.HourEndUtc
}

func (s *DescribeAuditStoragePriceResponseBody) GetHourStartUtc() *int64 {
	return s.HourStartUtc
}

func (s *DescribeAuditStoragePriceResponseBody) GetPriceStatus() *string {
	return s.PriceStatus
}

func (s *DescribeAuditStoragePriceResponseBody) GetPriceUnit() *string {
	return s.PriceUnit
}

func (s *DescribeAuditStoragePriceResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAuditStoragePriceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAuditStoragePriceResponseBody) GetSampleFinishedAtUtc() *int64 {
	return s.SampleFinishedAtUtc
}

func (s *DescribeAuditStoragePriceResponseBody) GetSampleStartedAtUtc() *int64 {
	return s.SampleStartedAtUtc
}

func (s *DescribeAuditStoragePriceResponseBody) GetSealedAtUtc() *int64 {
	return s.SealedAtUtc
}

func (s *DescribeAuditStoragePriceResponseBody) GetStorageBytes() *int64 {
	return s.StorageBytes
}

func (s *DescribeAuditStoragePriceResponseBody) GetUnitPrice() *string {
	return s.UnitPrice
}

func (s *DescribeAuditStoragePriceResponseBody) GetUsageStatus() *string {
	return s.UsageStatus
}

func (s *DescribeAuditStoragePriceResponseBody) SetBillable(v bool) *DescribeAuditStoragePriceResponseBody {
	s.Billable = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetBillableStorageBytes(v int64) *DescribeAuditStoragePriceResponseBody {
	s.BillableStorageBytes = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetCurrency(v string) *DescribeAuditStoragePriceResponseBody {
	s.Currency = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetDBInstanceId(v string) *DescribeAuditStoragePriceResponseBody {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetEstimateHours(v int32) *DescribeAuditStoragePriceResponseBody {
	s.EstimateHours = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetEstimateSource(v string) *DescribeAuditStoragePriceResponseBody {
	s.EstimateSource = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetEstimatedCost(v string) *DescribeAuditStoragePriceResponseBody {
	s.EstimatedCost = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetEstimatedStorageGB(v string) *DescribeAuditStoragePriceResponseBody {
	s.EstimatedStorageGB = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetHourEndUtc(v int64) *DescribeAuditStoragePriceResponseBody {
	s.HourEndUtc = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetHourStartUtc(v int64) *DescribeAuditStoragePriceResponseBody {
	s.HourStartUtc = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetPriceStatus(v string) *DescribeAuditStoragePriceResponseBody {
	s.PriceStatus = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetPriceUnit(v string) *DescribeAuditStoragePriceResponseBody {
	s.PriceUnit = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetRegionId(v string) *DescribeAuditStoragePriceResponseBody {
	s.RegionId = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetRequestId(v string) *DescribeAuditStoragePriceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetSampleFinishedAtUtc(v int64) *DescribeAuditStoragePriceResponseBody {
	s.SampleFinishedAtUtc = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetSampleStartedAtUtc(v int64) *DescribeAuditStoragePriceResponseBody {
	s.SampleStartedAtUtc = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetSealedAtUtc(v int64) *DescribeAuditStoragePriceResponseBody {
	s.SealedAtUtc = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetStorageBytes(v int64) *DescribeAuditStoragePriceResponseBody {
	s.StorageBytes = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetUnitPrice(v string) *DescribeAuditStoragePriceResponseBody {
	s.UnitPrice = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) SetUsageStatus(v string) *DescribeAuditStoragePriceResponseBody {
	s.UsageStatus = &v
	return s
}

func (s *DescribeAuditStoragePriceResponseBody) Validate() error {
	return dara.Validate(s)
}
