// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMyFocusResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListMyFocusResourceResponseBodyData) *ListMyFocusResourceResponseBody
	GetData() []*ListMyFocusResourceResponseBodyData
	SetErrorCode(v string) *ListMyFocusResourceResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListMyFocusResourceResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListMyFocusResourceResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListMyFocusResourceResponseBody
	GetRequestId() *string
}

type ListMyFocusResourceResponseBody struct {
	// The list of resources that match the filter conditions. If no resources match the conditions, an empty list is returned.
	Data []*ListMyFocusResourceResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The error code returned when the call fails. The example indicates an internal server error.
	//
	// example:
	//
	// INTERNAL_SERVER_ERROR
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails. The example indicates a database operation failure.
	//
	// example:
	//
	// Database operation failed
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the error response. The example indicates that the server encountered an unexpected exception.
	//
	// example:
	//
	// 500
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID of the current call, which can be used to query request logs and troubleshoot exceptions.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListMyFocusResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMyFocusResourceResponseBody) GoString() string {
	return s.String()
}

func (s *ListMyFocusResourceResponseBody) GetData() []*ListMyFocusResourceResponseBodyData {
	return s.Data
}

func (s *ListMyFocusResourceResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListMyFocusResourceResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListMyFocusResourceResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListMyFocusResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMyFocusResourceResponseBody) SetData(v []*ListMyFocusResourceResponseBodyData) *ListMyFocusResourceResponseBody {
	s.Data = v
	return s
}

func (s *ListMyFocusResourceResponseBody) SetErrorCode(v string) *ListMyFocusResourceResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListMyFocusResourceResponseBody) SetErrorMsg(v string) *ListMyFocusResourceResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListMyFocusResourceResponseBody) SetHttpCode(v int32) *ListMyFocusResourceResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListMyFocusResourceResponseBody) SetRequestId(v string) *ListMyFocusResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMyFocusResourceResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMyFocusResourceResponseBodyData struct {
	// The extended information saved in the watchlist entry. The console saves the region of the resource as a JSON string.
	//
	// example:
	//
	// {"regionId":"cn-hangzhou"}
	ResExt *string `json:"resExt,omitempty" xml:"resExt,omitempty"`
	// The project name or quota name of the watchlist entry.
	//
	// example:
	//
	// example_project
	ResName *string `json:"resName,omitempty" xml:"resName,omitempty"`
	// The resource type of the watchlist entry. The value is PROJECT for projects.
	//
	// example:
	//
	// PROJECT
	ResType *string `json:"resType,omitempty" xml:"resType,omitempty"`
}

func (s ListMyFocusResourceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListMyFocusResourceResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListMyFocusResourceResponseBodyData) GetResExt() *string {
	return s.ResExt
}

func (s *ListMyFocusResourceResponseBodyData) GetResName() *string {
	return s.ResName
}

func (s *ListMyFocusResourceResponseBodyData) GetResType() *string {
	return s.ResType
}

func (s *ListMyFocusResourceResponseBodyData) SetResExt(v string) *ListMyFocusResourceResponseBodyData {
	s.ResExt = &v
	return s
}

func (s *ListMyFocusResourceResponseBodyData) SetResName(v string) *ListMyFocusResourceResponseBodyData {
	s.ResName = &v
	return s
}

func (s *ListMyFocusResourceResponseBodyData) SetResType(v string) *ListMyFocusResourceResponseBodyData {
	s.ResType = &v
	return s
}

func (s *ListMyFocusResourceResponseBodyData) Validate() error {
	return dara.Validate(s)
}
