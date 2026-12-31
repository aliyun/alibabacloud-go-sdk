// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKgDataClearResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetKgDataClearResultResponseBody
	GetCode() *string
	SetData(v *GetKgDataClearResultResponseBodyData) *GetKgDataClearResultResponseBody
	GetData() *GetKgDataClearResultResponseBodyData
	SetHttpStatusCode(v int32) *GetKgDataClearResultResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetKgDataClearResultResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetKgDataClearResultResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetKgDataClearResultResponseBody
	GetSuccess() *bool
}

type GetKgDataClearResultResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The data purge result.
	Data *GetKgDataClearResultResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The backend exception details.
	//
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetKgDataClearResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetKgDataClearResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetKgDataClearResultResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetKgDataClearResultResponseBody) GetData() *GetKgDataClearResultResponseBodyData {
	return s.Data
}

func (s *GetKgDataClearResultResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetKgDataClearResultResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetKgDataClearResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetKgDataClearResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetKgDataClearResultResponseBody) SetCode(v string) *GetKgDataClearResultResponseBody {
	s.Code = &v
	return s
}

func (s *GetKgDataClearResultResponseBody) SetData(v *GetKgDataClearResultResponseBodyData) *GetKgDataClearResultResponseBody {
	s.Data = v
	return s
}

func (s *GetKgDataClearResultResponseBody) SetHttpStatusCode(v int32) *GetKgDataClearResultResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetKgDataClearResultResponseBody) SetMessage(v string) *GetKgDataClearResultResponseBody {
	s.Message = &v
	return s
}

func (s *GetKgDataClearResultResponseBody) SetRequestId(v string) *GetKgDataClearResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetKgDataClearResultResponseBody) SetSuccess(v bool) *GetKgDataClearResultResponseBody {
	s.Success = &v
	return s
}

func (s *GetKgDataClearResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKgDataClearResultResponseBodyData struct {
	// The error code.
	//
	// example:
	//
	// SUCCESS
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The failure details.
	//
	// example:
	//
	// test
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The status of the business task.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetKgDataClearResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetKgDataClearResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetKgDataClearResultResponseBodyData) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetKgDataClearResultResponseBodyData) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetKgDataClearResultResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetKgDataClearResultResponseBodyData) SetErrorCode(v string) *GetKgDataClearResultResponseBodyData {
	s.ErrorCode = &v
	return s
}

func (s *GetKgDataClearResultResponseBodyData) SetErrorMessage(v string) *GetKgDataClearResultResponseBodyData {
	s.ErrorMessage = &v
	return s
}

func (s *GetKgDataClearResultResponseBodyData) SetStatus(v string) *GetKgDataClearResultResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetKgDataClearResultResponseBodyData) Validate() error {
	return dara.Validate(s)
}
