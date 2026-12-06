// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartAppInstanceLoginForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *StartAppInstanceLoginForPartnerResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *StartAppInstanceLoginForPartnerResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *StartAppInstanceLoginForPartnerResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *StartAppInstanceLoginForPartnerResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *StartAppInstanceLoginForPartnerResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *StartAppInstanceLoginForPartnerResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *StartAppInstanceLoginForPartnerResponseBodyModule) *StartAppInstanceLoginForPartnerResponseBody
	GetModule() *StartAppInstanceLoginForPartnerResponseBodyModule
	SetRequestId(v string) *StartAppInstanceLoginForPartnerResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *StartAppInstanceLoginForPartnerResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *StartAppInstanceLoginForPartnerResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *StartAppInstanceLoginForPartnerResponseBody
	GetSynchro() *bool
}

type StartAppInstanceLoginForPartnerResponseBody struct {
	// The access denial details returned by the gateway, typically a JSON string. Used only when authentication fails and the gateway provides details.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Specifies whether the error response allows retries. If true is returned, you can determine whether to retry based on the error message.
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The application name carried in the response, used to locate the service that generated the response.
	//
	// example:
	//
	// msea-app-builder
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code carried in the response, used to supplement error diagnostics.
	//
	// example:
	//
	// INVALID_ARGUMENT
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message carried in the response, used to supplement the error context.
	//
	// example:
	//
	// The BizId parameter is invalid
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The list of parameters for the error message. Returned only when the error response carries parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The logon initiation result, which returns a flow or a challenge based on the selected mode.
	Module *StartAppInstanceLoginForPartnerResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the API request, used to correlate request logs and troubleshoot issues.
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The root cause error code carried in the response for issue troubleshooting.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The root cause error description carried in the response for issue troubleshooting.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// The synchronous execution flag in the common response. Refer to Module for the business processing result.
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s StartAppInstanceLoginForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StartAppInstanceLoginForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetModule() *StartAppInstanceLoginForPartnerResponseBodyModule {
	return s.Module
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *StartAppInstanceLoginForPartnerResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetAccessDeniedDetail(v string) *StartAppInstanceLoginForPartnerResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetAllowRetry(v bool) *StartAppInstanceLoginForPartnerResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetAppName(v string) *StartAppInstanceLoginForPartnerResponseBody {
	s.AppName = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetDynamicCode(v string) *StartAppInstanceLoginForPartnerResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetDynamicMessage(v string) *StartAppInstanceLoginForPartnerResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetErrorArgs(v []interface{}) *StartAppInstanceLoginForPartnerResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetModule(v *StartAppInstanceLoginForPartnerResponseBodyModule) *StartAppInstanceLoginForPartnerResponseBody {
	s.Module = v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetRequestId(v string) *StartAppInstanceLoginForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetRootErrorCode(v string) *StartAppInstanceLoginForPartnerResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetRootErrorMsg(v string) *StartAppInstanceLoginForPartnerResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) SetSynchro(v bool) *StartAppInstanceLoginForPartnerResponseBody {
	s.Synchro = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartAppInstanceLoginForPartnerResponseBodyModule struct {
	// The instance logon challenge.
	Challenge *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge `json:"Challenge,omitempty" xml:"Challenge,omitempty" type:"Struct"`
	// The logon flow returned when the v2 status is CONTINUE.
	Flow *AppLoginFlow `json:"Flow,omitempty" xml:"Flow,omitempty"`
	// Returns CONTINUE for v2, and CHALLENGE_REQUIRED upon success in legacy mode.
	//
	// example:
	//
	// CONTINUE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s StartAppInstanceLoginForPartnerResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s StartAppInstanceLoginForPartnerResponseBodyModule) GoString() string {
	return s.String()
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModule) GetChallenge() *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge {
	return s.Challenge
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModule) GetFlow() *AppLoginFlow {
	return s.Flow
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModule) GetStatus() *string {
	return s.Status
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModule) SetChallenge(v *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) *StartAppInstanceLoginForPartnerResponseBodyModule {
	s.Challenge = v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModule) SetFlow(v *AppLoginFlow) *StartAppInstanceLoginForPartnerResponseBodyModule {
	s.Flow = v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModule) SetStatus(v string) *StartAppInstanceLoginForPartnerResponseBodyModule {
	s.Status = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModule) Validate() error {
	if s.Challenge != nil {
		if err := s.Challenge.Validate(); err != nil {
			return err
		}
	}
	if s.Flow != nil {
		if err := s.Flow.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartAppInstanceLoginForPartnerResponseBodyModuleChallenge struct {
	// The logon challenge ID.
	//
	// example:
	//
	// 3ef1fb5b-ddcf-4050-b3e2-294cc8fa4538
	ChallengeId *string `json:"ChallengeId,omitempty" xml:"ChallengeId,omitempty"`
	// The validity period of the challenge in seconds.
	//
	// example:
	//
	// 300
	ExpiresIn *int32 `json:"ExpiresIn,omitempty" xml:"ExpiresIn,omitempty"`
	// The number of seconds to wait before resending the verification code.
	//
	// example:
	//
	// 60
	ResendAfterSeconds *int32 `json:"ResendAfterSeconds,omitempty" xml:"ResendAfterSeconds,omitempty"`
	// The logon method type. The initial version supports PHONE_OTP.
	//
	// example:
	//
	// PHONE_OTP
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) String() string {
	return dara.Prettify(s)
}

func (s StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) GoString() string {
	return s.String()
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) GetChallengeId() *string {
	return s.ChallengeId
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) GetExpiresIn() *int32 {
	return s.ExpiresIn
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) GetResendAfterSeconds() *int32 {
	return s.ResendAfterSeconds
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) GetType() *string {
	return s.Type
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) SetChallengeId(v string) *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge {
	s.ChallengeId = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) SetExpiresIn(v int32) *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge {
	s.ExpiresIn = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) SetResendAfterSeconds(v int32) *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge {
	s.ResendAfterSeconds = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) SetType(v string) *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge {
	s.Type = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponseBodyModuleChallenge) Validate() error {
	return dara.Validate(s)
}
