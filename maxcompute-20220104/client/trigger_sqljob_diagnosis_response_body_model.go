// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerSQLJobDiagnosisResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TriggerSQLJobDiagnosisResponseBodyData) *TriggerSQLJobDiagnosisResponseBody
	GetData() *TriggerSQLJobDiagnosisResponseBodyData
	SetErrorCode(v string) *TriggerSQLJobDiagnosisResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TriggerSQLJobDiagnosisResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *TriggerSQLJobDiagnosisResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *TriggerSQLJobDiagnosisResponseBody
	GetRequestId() *string
}

type TriggerSQLJobDiagnosisResponseBody struct {
	// The information about the real-time diagnostic task.
	Data *TriggerSQLJobDiagnosisResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This parameter is empty if the request is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the request is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The status code in the response body. This parameter is empty if the request is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique ID of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s TriggerSQLJobDiagnosisResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TriggerSQLJobDiagnosisResponseBody) GoString() string {
	return s.String()
}

func (s *TriggerSQLJobDiagnosisResponseBody) GetData() *TriggerSQLJobDiagnosisResponseBodyData {
	return s.Data
}

func (s *TriggerSQLJobDiagnosisResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TriggerSQLJobDiagnosisResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TriggerSQLJobDiagnosisResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *TriggerSQLJobDiagnosisResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TriggerSQLJobDiagnosisResponseBody) SetData(v *TriggerSQLJobDiagnosisResponseBodyData) *TriggerSQLJobDiagnosisResponseBody {
	s.Data = v
	return s
}

func (s *TriggerSQLJobDiagnosisResponseBody) SetErrorCode(v string) *TriggerSQLJobDiagnosisResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TriggerSQLJobDiagnosisResponseBody) SetErrorMsg(v string) *TriggerSQLJobDiagnosisResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TriggerSQLJobDiagnosisResponseBody) SetHttpCode(v int32) *TriggerSQLJobDiagnosisResponseBody {
	s.HttpCode = &v
	return s
}

func (s *TriggerSQLJobDiagnosisResponseBody) SetRequestId(v string) *TriggerSQLJobDiagnosisResponseBody {
	s.RequestId = &v
	return s
}

func (s *TriggerSQLJobDiagnosisResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TriggerSQLJobDiagnosisResponseBodyData struct {
	// The ID of the real-time diagnostic task. You can use this ID to call GetSQLJobDiagnosis to query the results.
	//
	// example:
	//
	// 5f6db3ed-0331-30a1-b657-b64621d1eb15
	JobInsightId *string `json:"jobInsightId,omitempty" xml:"jobInsightId,omitempty"`
}

func (s TriggerSQLJobDiagnosisResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TriggerSQLJobDiagnosisResponseBodyData) GoString() string {
	return s.String()
}

func (s *TriggerSQLJobDiagnosisResponseBodyData) GetJobInsightId() *string {
	return s.JobInsightId
}

func (s *TriggerSQLJobDiagnosisResponseBodyData) SetJobInsightId(v string) *TriggerSQLJobDiagnosisResponseBodyData {
	s.JobInsightId = &v
	return s
}

func (s *TriggerSQLJobDiagnosisResponseBodyData) Validate() error {
	return dara.Validate(s)
}
