// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditStorageUsageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBillable(v bool) *DescribeAuditStorageUsageResponseBody
	GetBillable() *bool
	SetBillableStorageBytes(v int64) *DescribeAuditStorageUsageResponseBody
	GetBillableStorageBytes() *int64
	SetDBInstanceId(v string) *DescribeAuditStorageUsageResponseBody
	GetDBInstanceId() *string
	SetHourEndUtc(v int64) *DescribeAuditStorageUsageResponseBody
	GetHourEndUtc() *int64
	SetHourStartUtc(v int64) *DescribeAuditStorageUsageResponseBody
	GetHourStartUtc() *int64
	SetRequestId(v string) *DescribeAuditStorageUsageResponseBody
	GetRequestId() *string
	SetSampleFinishedAtUtc(v int64) *DescribeAuditStorageUsageResponseBody
	GetSampleFinishedAtUtc() *int64
	SetSampleStartedAtUtc(v int64) *DescribeAuditStorageUsageResponseBody
	GetSampleStartedAtUtc() *int64
	SetSealedAtUtc(v int64) *DescribeAuditStorageUsageResponseBody
	GetSealedAtUtc() *int64
	SetStorageBytes(v int64) *DescribeAuditStorageUsageResponseBody
	GetStorageBytes() *int64
	SetUsageStatus(v string) *DescribeAuditStorageUsageResponseBody
	GetUsageStatus() *string
}

type DescribeAuditStorageUsageResponseBody struct {
	// The billing eligibility frozen for the hour.
	//
	// example:
	//
	// false
	Billable *bool `json:"Billable,omitempty" xml:"Billable,omitempty"`
	// The most recently sampled billable bytes. This value is not the billed amount.
	//
	// example:
	//
	// 1
	BillableStorageBytes *int64 `json:"BillableStorageBytes,omitempty" xml:"BillableStorageBytes,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The end time of the attributed hour in UNIX seconds.
	//
	// example:
	//
	// 1
	HourEndUtc *int64 `json:"HourEndUtc,omitempty" xml:"HourEndUtc,omitempty"`
	// The start time of the attributed hour in UNIX seconds.
	//
	// example:
	//
	// 1
	HourStartUtc *int64 `json:"HourStartUtc,omitempty" xml:"HourStartUtc,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The actual end time of the sampling in UNIX seconds.
	//
	// example:
	//
	// 1
	SampleFinishedAtUtc *int64 `json:"SampleFinishedAtUtc,omitempty" xml:"SampleFinishedAtUtc,omitempty"`
	// The actual start time of the sampling in UNIX seconds.
	//
	// example:
	//
	// 1
	SampleStartedAtUtc *int64 `json:"SampleStartedAtUtc,omitempty" xml:"SampleStartedAtUtc,omitempty"`
	// The account sealing time in UNIX seconds.
	//
	// example:
	//
	// 1
	SealedAtUtc *int64 `json:"SealedAtUtc,omitempty" xml:"SealedAtUtc,omitempty"`
	// The total physical bytes of data. This field is empty when data collection is pending.
	//
	// example:
	//
	// 1
	StorageBytes *int64 `json:"StorageBytes,omitempty" xml:"StorageBytes,omitempty"`
	// PENDING/CURRENT/STALE
	//
	// example:
	//
	// example
	UsageStatus *string `json:"UsageStatus,omitempty" xml:"UsageStatus,omitempty"`
}

func (s DescribeAuditStorageUsageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditStorageUsageResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAuditStorageUsageResponseBody) GetBillable() *bool {
	return s.Billable
}

func (s *DescribeAuditStorageUsageResponseBody) GetBillableStorageBytes() *int64 {
	return s.BillableStorageBytes
}

func (s *DescribeAuditStorageUsageResponseBody) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeAuditStorageUsageResponseBody) GetHourEndUtc() *int64 {
	return s.HourEndUtc
}

func (s *DescribeAuditStorageUsageResponseBody) GetHourStartUtc() *int64 {
	return s.HourStartUtc
}

func (s *DescribeAuditStorageUsageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAuditStorageUsageResponseBody) GetSampleFinishedAtUtc() *int64 {
	return s.SampleFinishedAtUtc
}

func (s *DescribeAuditStorageUsageResponseBody) GetSampleStartedAtUtc() *int64 {
	return s.SampleStartedAtUtc
}

func (s *DescribeAuditStorageUsageResponseBody) GetSealedAtUtc() *int64 {
	return s.SealedAtUtc
}

func (s *DescribeAuditStorageUsageResponseBody) GetStorageBytes() *int64 {
	return s.StorageBytes
}

func (s *DescribeAuditStorageUsageResponseBody) GetUsageStatus() *string {
	return s.UsageStatus
}

func (s *DescribeAuditStorageUsageResponseBody) SetBillable(v bool) *DescribeAuditStorageUsageResponseBody {
	s.Billable = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetBillableStorageBytes(v int64) *DescribeAuditStorageUsageResponseBody {
	s.BillableStorageBytes = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetDBInstanceId(v string) *DescribeAuditStorageUsageResponseBody {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetHourEndUtc(v int64) *DescribeAuditStorageUsageResponseBody {
	s.HourEndUtc = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetHourStartUtc(v int64) *DescribeAuditStorageUsageResponseBody {
	s.HourStartUtc = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetRequestId(v string) *DescribeAuditStorageUsageResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetSampleFinishedAtUtc(v int64) *DescribeAuditStorageUsageResponseBody {
	s.SampleFinishedAtUtc = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetSampleStartedAtUtc(v int64) *DescribeAuditStorageUsageResponseBody {
	s.SampleStartedAtUtc = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetSealedAtUtc(v int64) *DescribeAuditStorageUsageResponseBody {
	s.SealedAtUtc = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetStorageBytes(v int64) *DescribeAuditStorageUsageResponseBody {
	s.StorageBytes = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) SetUsageStatus(v string) *DescribeAuditStorageUsageResponseBody {
	s.UsageStatus = &v
	return s
}

func (s *DescribeAuditStorageUsageResponseBody) Validate() error {
	return dara.Validate(s)
}
