// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitCspmAiReportResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *SubmitCspmAiReportResponseBody
	GetCode() *int32
	SetData(v *SubmitCspmAiReportResponseBodyData) *SubmitCspmAiReportResponseBody
	GetData() *SubmitCspmAiReportResponseBodyData
	SetRequestId(v string) *SubmitCspmAiReportResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitCspmAiReportResponseBody
	GetSuccess() *bool
}

type SubmitCspmAiReportResponseBody struct {
	// The status code of the API call. A value of 200 indicates success. If the call fails, an error code is returned, such as InvalidParam (invalid parameter) or InternalError (internal system error).
	//
	// example:
	//
	// 200
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The information about the report task. This parameter is returned after the task is submitted and includes the report ID, initial status, and generation mode.
	Data *SubmitCspmAiReportResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request. Alibaba Cloud generates a unique identifier for each request to help you troubleshoot issues.
	//
	// example:
	//
	// CB03A801-7A37-5686-8DC2-0B2A5E8B0011
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. Valid values:
	//
	// - true: The call is successful.
	//
	// - false: The call fails. If the call fails, the Code and Message parameters return the error code and error message.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitCspmAiReportResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitCspmAiReportResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitCspmAiReportResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *SubmitCspmAiReportResponseBody) GetData() *SubmitCspmAiReportResponseBodyData {
	return s.Data
}

func (s *SubmitCspmAiReportResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitCspmAiReportResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitCspmAiReportResponseBody) SetCode(v int32) *SubmitCspmAiReportResponseBody {
	s.Code = &v
	return s
}

func (s *SubmitCspmAiReportResponseBody) SetData(v *SubmitCspmAiReportResponseBodyData) *SubmitCspmAiReportResponseBody {
	s.Data = v
	return s
}

func (s *SubmitCspmAiReportResponseBody) SetRequestId(v string) *SubmitCspmAiReportResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitCspmAiReportResponseBody) SetSuccess(v bool) *SubmitCspmAiReportResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitCspmAiReportResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitCspmAiReportResponseBodyData struct {
	// The reserved field. The server in the current version does not return this field, and the value is always empty.
	//
	// example:
	//
	// 1779182000000
	CreatedTime *int64 `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The report generation pattern, which serves as an echo request for the Mode parameter. Currently, only HISTORY_DATA (generates a report based on historical check data) is supported.
	//
	// example:
	//
	// HISTORY_DATA
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the report, which is the unique identifier of the report task. The value is a 32-character hexadecimal string (a UUID without hyphens). You can use this ID to query the report by calling ListCspmAiReportHistory or export the report by calling ExportCspmAiReport.
	//
	// example:
	//
	// e25d171bf21a487b819a96d607641e36
	ReportId *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// The status of the report task (the value displayed externally). Valid values:
	//
	// - **PROCESSING**: The task is being processed.
	//
	// - **SUCCESS**: The report is generated.
	//
	// - **FAILED**: The task failed, including timeouts.
	//
	// When the submission API returns a response, the task is just created, and this field is always PROCESSING. To query the final status, call ListCspmAiReportHistory.
	//
	// example:
	//
	// PROCESSING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s SubmitCspmAiReportResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitCspmAiReportResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitCspmAiReportResponseBodyData) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *SubmitCspmAiReportResponseBodyData) GetMode() *string {
	return s.Mode
}

func (s *SubmitCspmAiReportResponseBodyData) GetReportId() *string {
	return s.ReportId
}

func (s *SubmitCspmAiReportResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *SubmitCspmAiReportResponseBodyData) SetCreatedTime(v int64) *SubmitCspmAiReportResponseBodyData {
	s.CreatedTime = &v
	return s
}

func (s *SubmitCspmAiReportResponseBodyData) SetMode(v string) *SubmitCspmAiReportResponseBodyData {
	s.Mode = &v
	return s
}

func (s *SubmitCspmAiReportResponseBodyData) SetReportId(v string) *SubmitCspmAiReportResponseBodyData {
	s.ReportId = &v
	return s
}

func (s *SubmitCspmAiReportResponseBodyData) SetStatus(v string) *SubmitCspmAiReportResponseBodyData {
	s.Status = &v
	return s
}

func (s *SubmitCspmAiReportResponseBodyData) Validate() error {
	return dara.Validate(s)
}
