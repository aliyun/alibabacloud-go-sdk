// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddMyFocusResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *AddMyFocusResourceResponseBodyData) *AddMyFocusResourceResponseBody
	GetData() *AddMyFocusResourceResponseBodyData
	SetErrorCode(v string) *AddMyFocusResourceResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *AddMyFocusResourceResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *AddMyFocusResourceResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *AddMyFocusResourceResponseBody
	GetRequestId() *string
}

type AddMyFocusResourceResponseBody struct {
	// The focused resource that is successfully added. The response returns the resource type, name, and extended information from the request.
	Data *AddMyFocusResourceResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// resType cannot be empty
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code corresponding to the error response. The example shows the status code for a request parameter validation failure.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID of the current call. You can use this ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s AddMyFocusResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddMyFocusResourceResponseBody) GoString() string {
	return s.String()
}

func (s *AddMyFocusResourceResponseBody) GetData() *AddMyFocusResourceResponseBodyData {
	return s.Data
}

func (s *AddMyFocusResourceResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *AddMyFocusResourceResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *AddMyFocusResourceResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *AddMyFocusResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddMyFocusResourceResponseBody) SetData(v *AddMyFocusResourceResponseBodyData) *AddMyFocusResourceResponseBody {
	s.Data = v
	return s
}

func (s *AddMyFocusResourceResponseBody) SetErrorCode(v string) *AddMyFocusResourceResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *AddMyFocusResourceResponseBody) SetErrorMsg(v string) *AddMyFocusResourceResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *AddMyFocusResourceResponseBody) SetHttpCode(v int32) *AddMyFocusResourceResponseBody {
	s.HttpCode = &v
	return s
}

func (s *AddMyFocusResourceResponseBody) SetRequestId(v string) *AddMyFocusResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddMyFocusResourceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddMyFocusResourceResponseBodyData struct {
	// The optional extended information saved with the focus entry. The console saves the region where the resource is located as a JSON string.
	//
	// example:
	//
	// {"regionId":"cn-hangzhou"}
	ResExt *string `json:"resExt,omitempty" xml:"resExt,omitempty"`
	// The name of the resource to focus on. Use the project name for projects and the quota name for quotas.
	//
	// example:
	//
	// example_project
	ResName *string `json:"resName,omitempty" xml:"resName,omitempty"`
	// The type of the resource to focus on. Use PROJECT for projects.
	//
	// example:
	//
	// PROJECT
	ResType *string `json:"resType,omitempty" xml:"resType,omitempty"`
}

func (s AddMyFocusResourceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s AddMyFocusResourceResponseBodyData) GoString() string {
	return s.String()
}

func (s *AddMyFocusResourceResponseBodyData) GetResExt() *string {
	return s.ResExt
}

func (s *AddMyFocusResourceResponseBodyData) GetResName() *string {
	return s.ResName
}

func (s *AddMyFocusResourceResponseBodyData) GetResType() *string {
	return s.ResType
}

func (s *AddMyFocusResourceResponseBodyData) SetResExt(v string) *AddMyFocusResourceResponseBodyData {
	s.ResExt = &v
	return s
}

func (s *AddMyFocusResourceResponseBodyData) SetResName(v string) *AddMyFocusResourceResponseBodyData {
	s.ResName = &v
	return s
}

func (s *AddMyFocusResourceResponseBodyData) SetResType(v string) *AddMyFocusResourceResponseBodyData {
	s.ResType = &v
	return s
}

func (s *AddMyFocusResourceResponseBodyData) Validate() error {
	return dara.Validate(s)
}
