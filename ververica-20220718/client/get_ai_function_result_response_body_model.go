// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAiFunctionResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAiFunctionResultResponseBodyData) *GetAiFunctionResultResponseBody
	GetData() *GetAiFunctionResultResponseBodyData
	SetErrorCode(v string) *GetAiFunctionResultResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetAiFunctionResultResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *GetAiFunctionResultResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAiFunctionResultResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAiFunctionResultResponseBody
	GetSuccess() *bool
}

type GetAiFunctionResultResponseBody struct {
	Data         *GetAiFunctionResultResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode    *string                              `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMessage *string                              `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	HttpCode     *int32                               `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId    *string                              `json:"requestId,omitempty" xml:"requestId,omitempty"`
	Success      *bool                                `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetAiFunctionResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAiFunctionResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetAiFunctionResultResponseBody) GetData() *GetAiFunctionResultResponseBodyData {
	return s.Data
}

func (s *GetAiFunctionResultResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAiFunctionResultResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetAiFunctionResultResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAiFunctionResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAiFunctionResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAiFunctionResultResponseBody) SetData(v *GetAiFunctionResultResponseBodyData) *GetAiFunctionResultResponseBody {
	s.Data = v
	return s
}

func (s *GetAiFunctionResultResponseBody) SetErrorCode(v string) *GetAiFunctionResultResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAiFunctionResultResponseBody) SetErrorMessage(v string) *GetAiFunctionResultResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetAiFunctionResultResponseBody) SetHttpCode(v int32) *GetAiFunctionResultResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAiFunctionResultResponseBody) SetRequestId(v string) *GetAiFunctionResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAiFunctionResultResponseBody) SetSuccess(v bool) *GetAiFunctionResultResponseBody {
	s.Success = &v
	return s
}

func (s *GetAiFunctionResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAiFunctionResultResponseBodyData struct {
	Dt              *string            `json:"dt,omitempty" xml:"dt,omitempty"`
	FunctionName    *string            `json:"functionName,omitempty" xml:"functionName,omitempty"`
	FunctionVersion *string            `json:"functionVersion,omitempty" xml:"functionVersion,omitempty"`
	Outputs         map[string]*string `json:"outputs,omitempty" xml:"outputs,omitempty"`
	RequestId       *string            `json:"requestId,omitempty" xml:"requestId,omitempty"`
	Status          *string            `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetAiFunctionResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAiFunctionResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAiFunctionResultResponseBodyData) GetDt() *string {
	return s.Dt
}

func (s *GetAiFunctionResultResponseBodyData) GetFunctionName() *string {
	return s.FunctionName
}

func (s *GetAiFunctionResultResponseBodyData) GetFunctionVersion() *string {
	return s.FunctionVersion
}

func (s *GetAiFunctionResultResponseBodyData) GetOutputs() map[string]*string {
	return s.Outputs
}

func (s *GetAiFunctionResultResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAiFunctionResultResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetAiFunctionResultResponseBodyData) SetDt(v string) *GetAiFunctionResultResponseBodyData {
	s.Dt = &v
	return s
}

func (s *GetAiFunctionResultResponseBodyData) SetFunctionName(v string) *GetAiFunctionResultResponseBodyData {
	s.FunctionName = &v
	return s
}

func (s *GetAiFunctionResultResponseBodyData) SetFunctionVersion(v string) *GetAiFunctionResultResponseBodyData {
	s.FunctionVersion = &v
	return s
}

func (s *GetAiFunctionResultResponseBodyData) SetOutputs(v map[string]*string) *GetAiFunctionResultResponseBodyData {
	s.Outputs = v
	return s
}

func (s *GetAiFunctionResultResponseBodyData) SetRequestId(v string) *GetAiFunctionResultResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *GetAiFunctionResultResponseBodyData) SetStatus(v string) *GetAiFunctionResultResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetAiFunctionResultResponseBodyData) Validate() error {
	return dara.Validate(s)
}
