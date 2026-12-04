// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobAnalyzeQuotaUsageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v map[string]interface{}) *GetJobAnalyzeQuotaUsageResponseBody
	GetData() map[string]interface{}
	SetErrorCode(v string) *GetJobAnalyzeQuotaUsageResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetJobAnalyzeQuotaUsageResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetJobAnalyzeQuotaUsageResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetJobAnalyzeQuotaUsageResponseBody
	GetRequestId() *string
}

type GetJobAnalyzeQuotaUsageResponseBody struct {
	Data      map[string]interface{} `json:"data,omitempty" xml:"data,omitempty"`
	ErrorCode *string                `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetJobAnalyzeQuotaUsageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaUsageResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) SetData(v map[string]interface{}) *GetJobAnalyzeQuotaUsageResponseBody {
	s.Data = v
	return s
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) SetErrorCode(v string) *GetJobAnalyzeQuotaUsageResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) SetErrorMsg(v string) *GetJobAnalyzeQuotaUsageResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) SetHttpCode(v int32) *GetJobAnalyzeQuotaUsageResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) SetRequestId(v string) *GetJobAnalyzeQuotaUsageResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageResponseBody) Validate() error {
	return dara.Validate(s)
}
