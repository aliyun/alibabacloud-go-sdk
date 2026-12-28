// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperationCustomizeReportChartRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChartIds(v string) *OperationCustomizeReportChartRequest
	GetChartIds() *string
	SetReportId(v int64) *OperationCustomizeReportChartRequest
	GetReportId() *int64
	SetResourceDirectoryAccountId(v int64) *OperationCustomizeReportChartRequest
	GetResourceDirectoryAccountId() *int64
}

type OperationCustomizeReportChartRequest struct {
	// The IDs of the report chart configurations. Separate multiple IDs with commas.
	//
	// > You can call the [DescribeChartList](~~DescribeChartList~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// CID_VUL_SUMMARY,CID_VUL_TREND,CID_VUL_OPERATION_TREND,CID_BASELINE_CHECK_SUMMARY,CID_BASELINE_CHECK_TREND,CID_BASELINE_CHECK_OPERATION_TREND
	ChartIds *string `json:"ChartIds,omitempty" xml:"ChartIds,omitempty"`
	// The report ID.
	//
	// > You can call the [DescribeCustomizeReportList](~~DescribeCustomizeReportList~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	ReportId *int64 `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s OperationCustomizeReportChartRequest) String() string {
	return dara.Prettify(s)
}

func (s OperationCustomizeReportChartRequest) GoString() string {
	return s.String()
}

func (s *OperationCustomizeReportChartRequest) GetChartIds() *string {
	return s.ChartIds
}

func (s *OperationCustomizeReportChartRequest) GetReportId() *int64 {
	return s.ReportId
}

func (s *OperationCustomizeReportChartRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *OperationCustomizeReportChartRequest) SetChartIds(v string) *OperationCustomizeReportChartRequest {
	s.ChartIds = &v
	return s
}

func (s *OperationCustomizeReportChartRequest) SetReportId(v int64) *OperationCustomizeReportChartRequest {
	s.ReportId = &v
	return s
}

func (s *OperationCustomizeReportChartRequest) SetResourceDirectoryAccountId(v int64) *OperationCustomizeReportChartRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *OperationCustomizeReportChartRequest) Validate() error {
	return dara.Validate(s)
}
