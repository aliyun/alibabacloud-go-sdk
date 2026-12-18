// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAppTranslateConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *UpdateAppTranslateConfigResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *UpdateAppTranslateConfigResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *UpdateAppTranslateConfigResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *UpdateAppTranslateConfigResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *UpdateAppTranslateConfigResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *UpdateAppTranslateConfigResponseBody
	GetErrorArgs() []interface{}
	SetModule(v bool) *UpdateAppTranslateConfigResponseBody
	GetModule() *bool
	SetRequestId(v string) *UpdateAppTranslateConfigResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *UpdateAppTranslateConfigResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *UpdateAppTranslateConfigResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *UpdateAppTranslateConfigResponseBody
	GetSynchro() *bool
}

type UpdateAppTranslateConfigResponseBody struct {
	// The details of the access denied error.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Specifies whether retries are allowed.
	//
	// example:
	//
	// False
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The name of the application.
	//
	// example:
	//
	// dewuApp
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code.
	//
	// example:
	//
	// ERROR-oo1
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message, which is used to replace `%s` in the **ErrMessage*	- response parameter. > If **ErrMessage*	- returns **The Value of Input Parameter %s is not valid*	- and **DynamicMessage*	- returns **DtsJobId**, it indicates that the **DtsJobId*	- request parameter is invalid.
	//
	// example:
	//
	// SYSTEM_ERROR
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The error arguments returned.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The response data.
	//
	// example:
	//
	// true
	Module *bool `json:"Module,omitempty" xml:"Module,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The error code.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The exception message.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// The reserved parameter.
	//
	// example:
	//
	// True
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s UpdateAppTranslateConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppTranslateConfigResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAppTranslateConfigResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *UpdateAppTranslateConfigResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *UpdateAppTranslateConfigResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *UpdateAppTranslateConfigResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *UpdateAppTranslateConfigResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *UpdateAppTranslateConfigResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *UpdateAppTranslateConfigResponseBody) GetModule() *bool {
	return s.Module
}

func (s *UpdateAppTranslateConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAppTranslateConfigResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *UpdateAppTranslateConfigResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *UpdateAppTranslateConfigResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *UpdateAppTranslateConfigResponseBody) SetAccessDeniedDetail(v string) *UpdateAppTranslateConfigResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetAllowRetry(v bool) *UpdateAppTranslateConfigResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetAppName(v string) *UpdateAppTranslateConfigResponseBody {
	s.AppName = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetDynamicCode(v string) *UpdateAppTranslateConfigResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetDynamicMessage(v string) *UpdateAppTranslateConfigResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetErrorArgs(v []interface{}) *UpdateAppTranslateConfigResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetModule(v bool) *UpdateAppTranslateConfigResponseBody {
	s.Module = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetRequestId(v string) *UpdateAppTranslateConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetRootErrorCode(v string) *UpdateAppTranslateConfigResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetRootErrorMsg(v string) *UpdateAppTranslateConfigResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) SetSynchro(v bool) *UpdateAppTranslateConfigResponseBody {
	s.Synchro = &v
	return s
}

func (s *UpdateAppTranslateConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
