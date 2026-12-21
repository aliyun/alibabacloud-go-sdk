// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitCspmAiReportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckScope(v string) *SubmitCspmAiReportRequest
	GetCheckScope() *string
	SetEndTime(v int64) *SubmitCspmAiReportRequest
	GetEndTime() *int64
	SetIdempotentKey(v string) *SubmitCspmAiReportRequest
	GetIdempotentKey() *string
	SetLang(v string) *SubmitCspmAiReportRequest
	GetLang() *string
	SetMode(v string) *SubmitCspmAiReportRequest
	GetMode() *string
	SetReportName(v string) *SubmitCspmAiReportRequest
	GetReportName() *string
	SetStartTime(v int64) *SubmitCspmAiReportRequest
	GetStartTime() *int64
	SetTaskId(v string) *SubmitCspmAiReportRequest
	GetTaskId() *string
	SetVendors(v []*string) *SubmitCspmAiReportRequest
	GetVendors() []*string
}

type SubmitCspmAiReportRequest struct {
	// The scope of check items. The value is a JSON array string. Each element contains the following fields: type (the level-1 category of the check item standard, which is the Type value returned by ListCheckStandard, such as AISPM, IDENTITY_PERMISSION, RISK, and COMPLIANCE) and standardIds (an array of level-2 category standard IDs, which are the Id values returned by ListCheckStandard). This parameter is required and must be a non-empty JSON array. Otherwise, the system returns InvalidParam.
	//
	// example:
	//
	// [{"type":"AISPM","standardIds":[1,2]},{"type":"COMPLIANCE","standardIds":[4,39]}]
	CheckScope *string `json:"CheckScope,omitempty" xml:"CheckScope,omitempty"`
	// The end time of the statistical scope for the report data. The value is a UNIX timestamp in milliseconds. This parameter is required and must be later than the value of StartTime. Otherwise, the system returns InvalidParam.
	//
	// example:
	//
	// 1779178400000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The reserved parameter. The server in the current version does not consume this parameter. Specifying this parameter does not take effect.
	//
	// example:
	//
	// demo-idempotent-key
	IdempotentKey *string `json:"IdempotentKey,omitempty" xml:"IdempotentKey,omitempty"`
	// The rendering language of the report. The value is stored in the filter snapshot and passed to the rendering service during the PDF rendering phase. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The report generation mode. Currently, only **HISTORY_DATA*	- (generates a report based on historical check data) is supported. If you specify other values, the system returns InvalidParam. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// HISTORY_DATA
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The name of the report. This parameter is optional. If you do not specify this parameter or leave it empty, the server automatically generates a name in the cspm_report_<13-digit millisecond timestamp> format.
	//
	// example:
	//
	// CSPM AI intelligent report
	ReportName *string `json:"ReportName,omitempty" xml:"ReportName,omitempty"`
	// The start time of the statistical scope for the report data. The value is a UNIX timestamp in milliseconds. This parameter is required and must be earlier than the value of EndTime. Otherwise, the system returns InvalidParam. This parameter is used to filter historical check data within the specified time range.
	//
	// example:
	//
	// 1778573600000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The reserved parameter. The server in the current version does not consume this parameter. Specifying this parameter does not take effect.
	//
	// example:
	//
	// demo-task-id
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The list of cloud vendors covered by the report. This parameter is required and cannot be an empty list. Otherwise, the system returns InvalidParam. Representative valid values:
	//
	// - **ALIYUN**: Alibaba Cloud
	//
	// - **TENCENT**: Tencent Cloud
	//
	// - **HUAWEICLOUD**: Huawei Cloud
	//
	// - **MICROSOFT**: Azure
	//
	// - **AWS**: Amazon Web Services (AWS)
	//
	// The backend does not perform closed enumeration validation on the values. Other vendor identifiers are subject to the actual support of the server.
	Vendors []*string `json:"Vendors,omitempty" xml:"Vendors,omitempty" type:"Repeated"`
}

func (s SubmitCspmAiReportRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitCspmAiReportRequest) GoString() string {
	return s.String()
}

func (s *SubmitCspmAiReportRequest) GetCheckScope() *string {
	return s.CheckScope
}

func (s *SubmitCspmAiReportRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *SubmitCspmAiReportRequest) GetIdempotentKey() *string {
	return s.IdempotentKey
}

func (s *SubmitCspmAiReportRequest) GetLang() *string {
	return s.Lang
}

func (s *SubmitCspmAiReportRequest) GetMode() *string {
	return s.Mode
}

func (s *SubmitCspmAiReportRequest) GetReportName() *string {
	return s.ReportName
}

func (s *SubmitCspmAiReportRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *SubmitCspmAiReportRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *SubmitCspmAiReportRequest) GetVendors() []*string {
	return s.Vendors
}

func (s *SubmitCspmAiReportRequest) SetCheckScope(v string) *SubmitCspmAiReportRequest {
	s.CheckScope = &v
	return s
}

func (s *SubmitCspmAiReportRequest) SetEndTime(v int64) *SubmitCspmAiReportRequest {
	s.EndTime = &v
	return s
}

func (s *SubmitCspmAiReportRequest) SetIdempotentKey(v string) *SubmitCspmAiReportRequest {
	s.IdempotentKey = &v
	return s
}

func (s *SubmitCspmAiReportRequest) SetLang(v string) *SubmitCspmAiReportRequest {
	s.Lang = &v
	return s
}

func (s *SubmitCspmAiReportRequest) SetMode(v string) *SubmitCspmAiReportRequest {
	s.Mode = &v
	return s
}

func (s *SubmitCspmAiReportRequest) SetReportName(v string) *SubmitCspmAiReportRequest {
	s.ReportName = &v
	return s
}

func (s *SubmitCspmAiReportRequest) SetStartTime(v int64) *SubmitCspmAiReportRequest {
	s.StartTime = &v
	return s
}

func (s *SubmitCspmAiReportRequest) SetTaskId(v string) *SubmitCspmAiReportRequest {
	s.TaskId = &v
	return s
}

func (s *SubmitCspmAiReportRequest) SetVendors(v []*string) *SubmitCspmAiReportRequest {
	s.Vendors = v
	return s
}

func (s *SubmitCspmAiReportRequest) Validate() error {
	return dara.Validate(s)
}
