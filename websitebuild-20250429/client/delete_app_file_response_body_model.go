// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAppFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *DeleteAppFileResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *DeleteAppFileResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *DeleteAppFileResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *DeleteAppFileResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *DeleteAppFileResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *DeleteAppFileResponseBody
	GetErrorArgs() []interface{}
	SetModule(v bool) *DeleteAppFileResponseBody
	GetModule() *bool
	SetRequestId(v string) *DeleteAppFileResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *DeleteAppFileResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *DeleteAppFileResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *DeleteAppFileResponseBody
	GetSynchro() *bool
}

type DeleteAppFileResponseBody struct {
	// The access denied details.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Indicates whether a retry is allowed. Valid values:
	//
	// - false: No retry is allowed.
	//
	// - true: A retry is allowed.
	//
	// example:
	//
	// False
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The application name. The name can contain digits, letters, and hyphens (-). It must start with a letter, cannot end with a hyphen (-), and cannot exceed 36 characters in length.
	//
	// example:
	//
	// spring-cloud-b
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code.
	//
	// example:
	//
	// ERROR-oo1
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message, which is used to replace the `%s` placeholder in the **ErrMessage*	- response parameter.
	//
	// > If **ErrMessage*	- returns **The Value of Input Parameter %s is not valid*	- and **DynamicMessage*	- returns **DtsJobId**, the value of the request parameter **DtsJobId*	- is invalid.
	//
	// example:
	//
	// SYSTEM_ERROR
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The error parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The returned object.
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
	// The root error message.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// Indicates whether the request is processed synchronously.
	//
	// example:
	//
	// True
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s DeleteAppFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAppFileResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAppFileResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *DeleteAppFileResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *DeleteAppFileResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *DeleteAppFileResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *DeleteAppFileResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *DeleteAppFileResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *DeleteAppFileResponseBody) GetModule() *bool {
	return s.Module
}

func (s *DeleteAppFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAppFileResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *DeleteAppFileResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *DeleteAppFileResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *DeleteAppFileResponseBody) SetAccessDeniedDetail(v string) *DeleteAppFileResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetAllowRetry(v bool) *DeleteAppFileResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetAppName(v string) *DeleteAppFileResponseBody {
	s.AppName = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetDynamicCode(v string) *DeleteAppFileResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetDynamicMessage(v string) *DeleteAppFileResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetErrorArgs(v []interface{}) *DeleteAppFileResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *DeleteAppFileResponseBody) SetModule(v bool) *DeleteAppFileResponseBody {
	s.Module = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetRequestId(v string) *DeleteAppFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetRootErrorCode(v string) *DeleteAppFileResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetRootErrorMsg(v string) *DeleteAppFileResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *DeleteAppFileResponseBody) SetSynchro(v bool) *DeleteAppFileResponseBody {
	s.Synchro = &v
	return s
}

func (s *DeleteAppFileResponseBody) Validate() error {
	return dara.Validate(s)
}
