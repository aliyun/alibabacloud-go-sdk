// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReportGenerationTargetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *ReportGenerationTargetResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *ReportGenerationTargetResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *ReportGenerationTargetResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *ReportGenerationTargetResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *ReportGenerationTargetResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *ReportGenerationTargetResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *ReportGenerationTargetResponseBodyModule) *ReportGenerationTargetResponseBody
	GetModule() *ReportGenerationTargetResponseBodyModule
	SetRequestId(v string) *ReportGenerationTargetResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *ReportGenerationTargetResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *ReportGenerationTargetResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *ReportGenerationTargetResponseBody
	GetSynchro() *bool
}

type ReportGenerationTargetResponseBody struct {
	// The access denial details returned by the gateway, typically a JSON string. Used only when authentication fails and the gateway provides details.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Specifies whether retries are allowed for error responses. If true is returned, you can determine whether to retry based on the error message.
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The application name returned in the response. Used to identify the service that generated the response.
	//
	// example:
	//
	// msea-app-builder
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code returned in the response. Used to supplement error diagnostics.
	//
	// example:
	//
	// INVALID_ARGUMENT
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message returned in the response. Used to supplement the error context.
	//
	// example:
	//
	// Invalid BizId parameter
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The list of parameters for the error message. Returned only when the error response contains parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The acceptance result of the submission. Check Result to determine whether the request is registered, conflicted, or rejected.
	Module *ReportGenerationTargetResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the API request. Used to associate request logs and troubleshoot issues.
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The root cause error code returned in the response. Used for troubleshooting.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The root cause error message returned in the response. Used for troubleshooting.
	//
	// example:
	//
	// System error
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// The synchronous execution flag in the common response. For the business processing result, see Module.
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s ReportGenerationTargetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReportGenerationTargetResponseBody) GoString() string {
	return s.String()
}

func (s *ReportGenerationTargetResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *ReportGenerationTargetResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *ReportGenerationTargetResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *ReportGenerationTargetResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *ReportGenerationTargetResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *ReportGenerationTargetResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *ReportGenerationTargetResponseBody) GetModule() *ReportGenerationTargetResponseBodyModule {
	return s.Module
}

func (s *ReportGenerationTargetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReportGenerationTargetResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *ReportGenerationTargetResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *ReportGenerationTargetResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *ReportGenerationTargetResponseBody) SetAccessDeniedDetail(v string) *ReportGenerationTargetResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetAllowRetry(v bool) *ReportGenerationTargetResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetAppName(v string) *ReportGenerationTargetResponseBody {
	s.AppName = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetDynamicCode(v string) *ReportGenerationTargetResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetDynamicMessage(v string) *ReportGenerationTargetResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetErrorArgs(v []interface{}) *ReportGenerationTargetResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetModule(v *ReportGenerationTargetResponseBodyModule) *ReportGenerationTargetResponseBody {
	s.Module = v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetRequestId(v string) *ReportGenerationTargetResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetRootErrorCode(v string) *ReportGenerationTargetResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetRootErrorMsg(v string) *ReportGenerationTargetResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) SetSynchro(v bool) *ReportGenerationTargetResponseBody {
	s.Synchro = &v
	return s
}

func (s *ReportGenerationTargetResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ReportGenerationTargetResponseBodyModule struct {
	// The result status. RECEIVED indicates registration or identical resubmission. CONFLICT indicates a conflict with registered content. REJECTED indicates that the request does not meet parameter, access scope, or binding requirements.
	//
	// example:
	//
	// RECEIVED
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
}

func (s ReportGenerationTargetResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s ReportGenerationTargetResponseBodyModule) GoString() string {
	return s.String()
}

func (s *ReportGenerationTargetResponseBodyModule) GetResult() *string {
	return s.Result
}

func (s *ReportGenerationTargetResponseBodyModule) SetResult(v string) *ReportGenerationTargetResponseBodyModule {
	s.Result = &v
	return s
}

func (s *ReportGenerationTargetResponseBodyModule) Validate() error {
	return dara.Validate(s)
}
