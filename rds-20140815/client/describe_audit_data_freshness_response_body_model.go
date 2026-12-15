// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditDataFreshnessResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDataCompleteness(v *DescribeAuditDataFreshnessResponseBodyDataCompleteness) *DescribeAuditDataFreshnessResponseBody
	GetDataCompleteness() *DescribeAuditDataFreshnessResponseBodyDataCompleteness
	SetLastCheckedTime(v string) *DescribeAuditDataFreshnessResponseBody
	GetLastCheckedTime() *string
	SetLastSuccessfulIngestionTime(v string) *DescribeAuditDataFreshnessResponseBody
	GetLastSuccessfulIngestionTime() *string
	SetRequestId(v string) *DescribeAuditDataFreshnessResponseBody
	GetRequestId() *string
}

type DescribeAuditDataFreshnessResponseBody struct {
	// The data integrity information.
	//
	// example:
	//
	// {"Status":"READY","CompleteThrough":"2026-12-01T00:00:00Z","LatestEventTime":"2026-12-01T00:00:00Z","IngestionLagSeconds":1}
	DataCompleteness *DescribeAuditDataFreshnessResponseBodyDataCompleteness `json:"DataCompleteness,omitempty" xml:"DataCompleteness,omitempty" type:"Struct"`
	// The time of the last check.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LastCheckedTime *string `json:"LastCheckedTime,omitempty" xml:"LastCheckedTime,omitempty"`
	// The time of the last successful data lake ingestion.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LastSuccessfulIngestionTime *string `json:"LastSuccessfulIngestionTime,omitempty" xml:"LastSuccessfulIngestionTime,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeAuditDataFreshnessResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditDataFreshnessResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAuditDataFreshnessResponseBody) GetDataCompleteness() *DescribeAuditDataFreshnessResponseBodyDataCompleteness {
	return s.DataCompleteness
}

func (s *DescribeAuditDataFreshnessResponseBody) GetLastCheckedTime() *string {
	return s.LastCheckedTime
}

func (s *DescribeAuditDataFreshnessResponseBody) GetLastSuccessfulIngestionTime() *string {
	return s.LastSuccessfulIngestionTime
}

func (s *DescribeAuditDataFreshnessResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAuditDataFreshnessResponseBody) SetDataCompleteness(v *DescribeAuditDataFreshnessResponseBodyDataCompleteness) *DescribeAuditDataFreshnessResponseBody {
	s.DataCompleteness = v
	return s
}

func (s *DescribeAuditDataFreshnessResponseBody) SetLastCheckedTime(v string) *DescribeAuditDataFreshnessResponseBody {
	s.LastCheckedTime = &v
	return s
}

func (s *DescribeAuditDataFreshnessResponseBody) SetLastSuccessfulIngestionTime(v string) *DescribeAuditDataFreshnessResponseBody {
	s.LastSuccessfulIngestionTime = &v
	return s
}

func (s *DescribeAuditDataFreshnessResponseBody) SetRequestId(v string) *DescribeAuditDataFreshnessResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAuditDataFreshnessResponseBody) Validate() error {
	if s.DataCompleteness != nil {
		if err := s.DataCompleteness.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeAuditDataFreshnessResponseBodyDataCompleteness struct {
	// The data completeness end time.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	CompleteThrough *string `json:"CompleteThrough,omitempty" xml:"CompleteThrough,omitempty"`
	// The data lake ingestion latency, in seconds.
	//
	// example:
	//
	// 1
	IngestionLagSeconds *int64 `json:"IngestionLagSeconds,omitempty" xml:"IngestionLagSeconds,omitempty"`
	// The latest event time.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LatestEventTime *string `json:"LatestEventTime,omitempty" xml:"LatestEventTime,omitempty"`
	// The completeness status.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeAuditDataFreshnessResponseBodyDataCompleteness) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditDataFreshnessResponseBodyDataCompleteness) GoString() string {
	return s.String()
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) GetCompleteThrough() *string {
	return s.CompleteThrough
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) GetIngestionLagSeconds() *int64 {
	return s.IngestionLagSeconds
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) GetLatestEventTime() *string {
	return s.LatestEventTime
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) GetStatus() *string {
	return s.Status
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) SetCompleteThrough(v string) *DescribeAuditDataFreshnessResponseBodyDataCompleteness {
	s.CompleteThrough = &v
	return s
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) SetIngestionLagSeconds(v int64) *DescribeAuditDataFreshnessResponseBodyDataCompleteness {
	s.IngestionLagSeconds = &v
	return s
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) SetLatestEventTime(v string) *DescribeAuditDataFreshnessResponseBodyDataCompleteness {
	s.LatestEventTime = &v
	return s
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) SetStatus(v string) *DescribeAuditDataFreshnessResponseBodyDataCompleteness {
	s.Status = &v
	return s
}

func (s *DescribeAuditDataFreshnessResponseBodyDataCompleteness) Validate() error {
	return dara.Validate(s)
}
