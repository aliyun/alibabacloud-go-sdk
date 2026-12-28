// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImportAlertRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ImportAlertRulesResponseBody
	GetCode() *string
	SetData(v interface{}) *ImportAlertRulesResponseBody
	GetData() interface{}
	SetMessage(v string) *ImportAlertRulesResponseBody
	GetMessage() *string
	SetRequestId(v string) *ImportAlertRulesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ImportAlertRulesResponseBody
	GetSuccess() *bool
}

type ImportAlertRulesResponseBody struct {
	// The business response code in the response body. The value is 200 when batch processing results are returned.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The processing results of the current batch import. total is the number of rules processed individually, successCount is the number of successful imports, skippedCount is the number of skipped or failed rules, and results contains the individual processing results.
	//
	// example:
	//
	// {"total":1,"successCount":1,"skippedCount":0,"results":[{"ruleName":"[node-alerts] HighCpuUsage","ruleId":"2e3a241a-2b97-4d30-8454-4087ac104a5e","errorInfo":"Imported successfully","success":true}]}
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The error description when the entire batch import fails. An example is the field-level error cause when the rule list is empty, which corresponds to ParameterInvalid (HTTP 400). The final prompt from the gateway may include a prefix. This field is omitted when batch results are returned normally. For the processing description of a single rule, see data.results[].errorInfo.
	//
	// example:
	//
	// No rules to import
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 6B175268-4F7A-4C18-9B2A-3D56E259F0C1
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the batch import request successfully returned processing results. When the value is true, you can check data.results[].success to confirm whether each rule was imported successfully.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ImportAlertRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ImportAlertRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ImportAlertRulesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ImportAlertRulesResponseBody) GetData() interface{} {
	return s.Data
}

func (s *ImportAlertRulesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ImportAlertRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ImportAlertRulesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ImportAlertRulesResponseBody) SetCode(v string) *ImportAlertRulesResponseBody {
	s.Code = &v
	return s
}

func (s *ImportAlertRulesResponseBody) SetData(v interface{}) *ImportAlertRulesResponseBody {
	s.Data = v
	return s
}

func (s *ImportAlertRulesResponseBody) SetMessage(v string) *ImportAlertRulesResponseBody {
	s.Message = &v
	return s
}

func (s *ImportAlertRulesResponseBody) SetRequestId(v string) *ImportAlertRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ImportAlertRulesResponseBody) SetSuccess(v bool) *ImportAlertRulesResponseBody {
	s.Success = &v
	return s
}

func (s *ImportAlertRulesResponseBody) Validate() error {
	return dara.Validate(s)
}
