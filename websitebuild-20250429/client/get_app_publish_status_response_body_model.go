// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppPublishStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetAppPublishStatusResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *GetAppPublishStatusResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *GetAppPublishStatusResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *GetAppPublishStatusResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *GetAppPublishStatusResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *GetAppPublishStatusResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *GetAppPublishStatusResponseBodyModule) *GetAppPublishStatusResponseBody
	GetModule() *GetAppPublishStatusResponseBodyModule
	SetRequestId(v string) *GetAppPublishStatusResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *GetAppPublishStatusResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *GetAppPublishStatusResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *GetAppPublishStatusResponseBody
	GetSynchro() *bool
}

type GetAppPublishStatusResponseBody struct {
	// The detailed reasons for access denial.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Indicates whether retries are allowed.
	//
	// example:
	//
	// False
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The application name.
	//
	// example:
	//
	// or
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code.
	//
	// example:
	//
	// ERROR-oo1
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic message.
	//
	// example:
	//
	// SYSTEM_ERROR
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The returned error parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The response data.
	Module *GetAppPublishStatusResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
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

func (s GetAppPublishStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAppPublishStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetAppPublishStatusResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetAppPublishStatusResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *GetAppPublishStatusResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *GetAppPublishStatusResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *GetAppPublishStatusResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *GetAppPublishStatusResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *GetAppPublishStatusResponseBody) GetModule() *GetAppPublishStatusResponseBodyModule {
	return s.Module
}

func (s *GetAppPublishStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAppPublishStatusResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *GetAppPublishStatusResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *GetAppPublishStatusResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *GetAppPublishStatusResponseBody) SetAccessDeniedDetail(v string) *GetAppPublishStatusResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetAllowRetry(v bool) *GetAppPublishStatusResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetAppName(v string) *GetAppPublishStatusResponseBody {
	s.AppName = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetDynamicCode(v string) *GetAppPublishStatusResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetDynamicMessage(v string) *GetAppPublishStatusResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetErrorArgs(v []interface{}) *GetAppPublishStatusResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetModule(v *GetAppPublishStatusResponseBodyModule) *GetAppPublishStatusResponseBody {
	s.Module = v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetRequestId(v string) *GetAppPublishStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetRootErrorCode(v string) *GetAppPublishStatusResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetRootErrorMsg(v string) *GetAppPublishStatusResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) SetSynchro(v bool) *GetAppPublishStatusResponseBody {
	s.Synchro = &v
	return s
}

func (s *GetAppPublishStatusResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAppPublishStatusResponseBodyModule struct {
	// The SHA-256 digest of the build artifact for this build. The value starts with sha256:.
	//
	// example:
	//
	// sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	ArtifactDigest *string `json:"ArtifactDigest,omitempty" xml:"ArtifactDigest,omitempty"`
	// The review order number returned after WeChat accepts the review submission for this candidate. This field is returned as a string.
	//
	// example:
	//
	// 123456789
	AuditId *string `json:"AuditId,omitempty" xml:"AuditId,omitempty"`
	// The ID of the binding record generated after the server associates the upload ticket with the artifact.
	//
	// example:
	//
	// bind-123e4567-e89b-42d3-a456-426614174000
	BindingId *string `json:"BindingId,omitempty" xml:"BindingId,omitempty"`
	// Specifies whether quick rollback is supported.
	//
	// example:
	//
	// true
	CanQuickRevert *string `json:"CanQuickRevert,omitempty" xml:"CanQuickRevert,omitempty"`
	// The candidate version ID of the WeChat mini program bound to the publishing order.
	//
	// example:
	//
	// cand-123e4567-e89b-42d3-a456-426614174000
	CandidateId *string `json:"CandidateId,omitempty" xml:"CandidateId,omitempty"`
	// The current status of the candidate version. A value of PENDING_CONFIRMATION indicates that the version is ready and pending user confirmation.
	//
	// example:
	//
	// PENDING_CONFIRMATION
	CandidateStatus *string `json:"CandidateStatus,omitempty" xml:"CandidateStatus,omitempty"`
	// The Git commit hash used for this build.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef01234567
	CommitHash *string `json:"CommitHash,omitempty" xml:"CommitHash,omitempty"`
	// The current step number of the task.
	//
	// example:
	//
	// PRE_CHECK
	CurrentStep *string `json:"CurrentStep,omitempty" xml:"CurrentStep,omitempty"`
	// The code of the current publishing step.
	//
	// example:
	//
	// INIT
	CurrentStepCode *string `json:"CurrentStepCode,omitempty" xml:"CurrentStepCode,omitempty"`
	// The deployment channel.
	//
	// example:
	//
	// PC,WEAPP
	DeployChannel *string `json:"DeployChannel,omitempty" xml:"DeployChannel,omitempty"`
	// The application description.
	//
	// example:
	//
	// /bak->serverless.handler(2020091300200279)
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The publishing process.
	//
	// example:
	//
	// abc
	ErrorStep *string `json:"ErrorStep,omitempty" xml:"ErrorStep,omitempty"`
	// The code of the publishing step where the error occurred.
	//
	// example:
	//
	// BUILDING
	ErrorStepCode *string `json:"ErrorStepCode,omitempty" xml:"ErrorStepCode,omitempty"`
	// Indicates whether the task is completed.
	IsFinish *bool `json:"IsFinish,omitempty" xml:"IsFinish,omitempty"`
	// Indicates whether the call is successful. Valid values:
	//
	// - `true`: The call is successful.
	//
	// - `false`: The call failed.
	//
	// example:
	//
	// True
	IsSuccess *bool `json:"IsSuccess,omitempty" xml:"IsSuccess,omitempty"`
	// The additional information.
	//
	// example:
	//
	// common notify successfully.
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The sort order.
	//
	// example:
	//
	// DESC
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The code of the publishing order type.
	//
	// example:
	//
	// DEPLOY
	OrderTypeCode *string `json:"OrderTypeCode,omitempty" xml:"OrderTypeCode,omitempty"`
	// The task completion percentage.
	//
	// example:
	//
	// 20
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The AppID of the WeChat mini program bound to this release.
	//
	// example:
	//
	// wx0000000000000000
	PlatformAppid *string `json:"PlatformAppid,omitempty" xml:"PlatformAppid,omitempty"`
	// The plugin declaration fingerprint of this candidate, used to verify whether the declaration remains consistent upon confirmation.
	//
	// example:
	//
	// sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc
	PluginDeclarationHash *string `json:"PluginDeclarationHash,omitempty" xml:"PluginDeclarationHash,omitempty"`
	// The plugin declaration detection state of this artifact. A value of NO_PLUGINS_CONFIRMED indicates that the detection is completed and no plugin declarations are found.
	//
	// example:
	//
	// NO_PLUGINS_CONFIRMED
	PluginState *string `json:"PluginState,omitempty" xml:"PluginState,omitempty"`
	// The ID of the privacy statement draft associated with the current candidate.
	//
	// example:
	//
	// draft-123e4567-e89b-42d3-a456-426614174000
	PrivacyDraftId *string `json:"PrivacyDraftId,omitempty" xml:"PrivacyDraftId,omitempty"`
	// The version check value of the current privacy statement, used to check whether the corresponding privacy statement has changed upon confirmation.
	//
	// example:
	//
	// sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
	PrivacyRevision *string `json:"PrivacyRevision,omitempty" xml:"PrivacyRevision,omitempty"`
	// The structured diagnostics of the publishing process. This field is a JSON string and can be used to display categorized faults and corresponding actions.
	//
	// example:
	//
	// {"schema":"wxz.weapp-diagnostic/v1","stage":"WECHAT_UPLOAD","reason":"UPLOAD_UNKNOWN","action":"CHECK_STATUS","title":"Upload result pending verification","summary":"Query the status of the original publishing order first."}
	PublishDiagnostics *string `json:"PublishDiagnostics,omitempty" xml:"PublishDiagnostics,omitempty"`
	// The publishing purpose. A value of PREVIEW indicates the WeChat trial version, and PROD indicates the official release.
	//
	// example:
	//
	// PROD
	PublishEnv *string `json:"PublishEnv,omitempty" xml:"PublishEnv,omitempty"`
	// The publishing number.
	//
	// example:
	//
	// 123
	PublishNumber *string `json:"PublishNumber,omitempty" xml:"PublishNumber,omitempty"`
	// The publishing order number.
	//
	// example:
	//
	// 123
	PublishOrderId *int64 `json:"PublishOrderId,omitempty" xml:"PublishOrderId,omitempty"`
	// The scheduled publishing time in UTC format yyyy-MM-dd\"T\"HH:mm:ss.SSS\"Z\".
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ss.SSSZ
	//
	// example:
	//
	// 123123
	PublishTime *string `json:"PublishTime,omitempty" xml:"PublishTime,omitempty"`
	// The readback state of the WeChat privacy statement. A value of READY indicates that the readback is ready.
	//
	// example:
	//
	// READY
	ReadbackStatus *string `json:"ReadbackStatus,omitempty" xml:"ReadbackStatus,omitempty"`
	// The site ID.
	//
	// example:
	//
	// 865181640657408
	SiteId *string `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
	// The list of publishing step codes.
	StepCodes []*string `json:"StepCodes,omitempty" xml:"StepCodes,omitempty" type:"Repeated"`
	// The error level. Valid values: FATAL, ERROR, WARNING, and CRITICAL.
	Steps []*string `json:"Steps,omitempty" xml:"Steps,omitempty" type:"Repeated"`
	// The publishing subchannel.
	//
	// example:
	//
	// wx0123456789abcdef
	Subchannel *string `json:"Subchannel,omitempty" xml:"Subchannel,omitempty"`
	// The processing state of the review submission intent. A value of SUBMITTED indicates that WeChat has accepted the review submission.
	//
	// example:
	//
	// SUBMITTED
	SubmitIntentStatus *string `json:"SubmitIntentStatus,omitempty" xml:"SubmitIntentStatus,omitempty"`
	// The last update time of the publishing status, in Unix timestamp format and measured in milliseconds.
	//
	// example:
	//
	// 1795363200000
	UpdatedAt *int64 `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
	// The ID of the attempt record used to distinguish different upload executions under the same candidate.
	//
	// example:
	//
	// attempt-123e4567-e89b-42d3-a456-426614174000
	UploadAttemptId *string `json:"UploadAttemptId,omitempty" xml:"UploadAttemptId,omitempty"`
	// The upload lease state for this upload. A value of RELEASED indicates that the lease is released.
	//
	// example:
	//
	// RELEASED
	UploadLeaseState *string `json:"UploadLeaseState,omitempty" xml:"UploadLeaseState,omitempty"`
	// The sequence number of the upload for the same WeChat mini program, used to verify the upload corresponding to this candidate.
	//
	// example:
	//
	// 1
	UploadSequence *int64 `json:"UploadSequence,omitempty" xml:"UploadSequence,omitempty"`
	// The processing state of the upload ticket for this upload. A value of UPLOADED indicates that the upload corresponding to this ticket is confirmed as completed.
	//
	// example:
	//
	// UPLOADED
	UploadTicketState *string `json:"UploadTicketState,omitempty" xml:"UploadTicketState,omitempty"`
}

func (s GetAppPublishStatusResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s GetAppPublishStatusResponseBodyModule) GoString() string {
	return s.String()
}

func (s *GetAppPublishStatusResponseBodyModule) GetArtifactDigest() *string {
	return s.ArtifactDigest
}

func (s *GetAppPublishStatusResponseBodyModule) GetAuditId() *string {
	return s.AuditId
}

func (s *GetAppPublishStatusResponseBodyModule) GetBindingId() *string {
	return s.BindingId
}

func (s *GetAppPublishStatusResponseBodyModule) GetCanQuickRevert() *string {
	return s.CanQuickRevert
}

func (s *GetAppPublishStatusResponseBodyModule) GetCandidateId() *string {
	return s.CandidateId
}

func (s *GetAppPublishStatusResponseBodyModule) GetCandidateStatus() *string {
	return s.CandidateStatus
}

func (s *GetAppPublishStatusResponseBodyModule) GetCommitHash() *string {
	return s.CommitHash
}

func (s *GetAppPublishStatusResponseBodyModule) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *GetAppPublishStatusResponseBodyModule) GetCurrentStepCode() *string {
	return s.CurrentStepCode
}

func (s *GetAppPublishStatusResponseBodyModule) GetDeployChannel() *string {
	return s.DeployChannel
}

func (s *GetAppPublishStatusResponseBodyModule) GetDescription() *string {
	return s.Description
}

func (s *GetAppPublishStatusResponseBodyModule) GetErrorStep() *string {
	return s.ErrorStep
}

func (s *GetAppPublishStatusResponseBodyModule) GetErrorStepCode() *string {
	return s.ErrorStepCode
}

func (s *GetAppPublishStatusResponseBodyModule) GetIsFinish() *bool {
	return s.IsFinish
}

func (s *GetAppPublishStatusResponseBodyModule) GetIsSuccess() *bool {
	return s.IsSuccess
}

func (s *GetAppPublishStatusResponseBodyModule) GetMsg() *string {
	return s.Msg
}

func (s *GetAppPublishStatusResponseBodyModule) GetOrderType() *string {
	return s.OrderType
}

func (s *GetAppPublishStatusResponseBodyModule) GetOrderTypeCode() *string {
	return s.OrderTypeCode
}

func (s *GetAppPublishStatusResponseBodyModule) GetPercent() *int32 {
	return s.Percent
}

func (s *GetAppPublishStatusResponseBodyModule) GetPlatformAppid() *string {
	return s.PlatformAppid
}

func (s *GetAppPublishStatusResponseBodyModule) GetPluginDeclarationHash() *string {
	return s.PluginDeclarationHash
}

func (s *GetAppPublishStatusResponseBodyModule) GetPluginState() *string {
	return s.PluginState
}

func (s *GetAppPublishStatusResponseBodyModule) GetPrivacyDraftId() *string {
	return s.PrivacyDraftId
}

func (s *GetAppPublishStatusResponseBodyModule) GetPrivacyRevision() *string {
	return s.PrivacyRevision
}

func (s *GetAppPublishStatusResponseBodyModule) GetPublishDiagnostics() *string {
	return s.PublishDiagnostics
}

func (s *GetAppPublishStatusResponseBodyModule) GetPublishEnv() *string {
	return s.PublishEnv
}

func (s *GetAppPublishStatusResponseBodyModule) GetPublishNumber() *string {
	return s.PublishNumber
}

func (s *GetAppPublishStatusResponseBodyModule) GetPublishOrderId() *int64 {
	return s.PublishOrderId
}

func (s *GetAppPublishStatusResponseBodyModule) GetPublishTime() *string {
	return s.PublishTime
}

func (s *GetAppPublishStatusResponseBodyModule) GetReadbackStatus() *string {
	return s.ReadbackStatus
}

func (s *GetAppPublishStatusResponseBodyModule) GetSiteId() *string {
	return s.SiteId
}

func (s *GetAppPublishStatusResponseBodyModule) GetStepCodes() []*string {
	return s.StepCodes
}

func (s *GetAppPublishStatusResponseBodyModule) GetSteps() []*string {
	return s.Steps
}

func (s *GetAppPublishStatusResponseBodyModule) GetSubchannel() *string {
	return s.Subchannel
}

func (s *GetAppPublishStatusResponseBodyModule) GetSubmitIntentStatus() *string {
	return s.SubmitIntentStatus
}

func (s *GetAppPublishStatusResponseBodyModule) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *GetAppPublishStatusResponseBodyModule) GetUploadAttemptId() *string {
	return s.UploadAttemptId
}

func (s *GetAppPublishStatusResponseBodyModule) GetUploadLeaseState() *string {
	return s.UploadLeaseState
}

func (s *GetAppPublishStatusResponseBodyModule) GetUploadSequence() *int64 {
	return s.UploadSequence
}

func (s *GetAppPublishStatusResponseBodyModule) GetUploadTicketState() *string {
	return s.UploadTicketState
}

func (s *GetAppPublishStatusResponseBodyModule) SetArtifactDigest(v string) *GetAppPublishStatusResponseBodyModule {
	s.ArtifactDigest = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetAuditId(v string) *GetAppPublishStatusResponseBodyModule {
	s.AuditId = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetBindingId(v string) *GetAppPublishStatusResponseBodyModule {
	s.BindingId = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetCanQuickRevert(v string) *GetAppPublishStatusResponseBodyModule {
	s.CanQuickRevert = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetCandidateId(v string) *GetAppPublishStatusResponseBodyModule {
	s.CandidateId = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetCandidateStatus(v string) *GetAppPublishStatusResponseBodyModule {
	s.CandidateStatus = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetCommitHash(v string) *GetAppPublishStatusResponseBodyModule {
	s.CommitHash = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetCurrentStep(v string) *GetAppPublishStatusResponseBodyModule {
	s.CurrentStep = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetCurrentStepCode(v string) *GetAppPublishStatusResponseBodyModule {
	s.CurrentStepCode = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetDeployChannel(v string) *GetAppPublishStatusResponseBodyModule {
	s.DeployChannel = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetDescription(v string) *GetAppPublishStatusResponseBodyModule {
	s.Description = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetErrorStep(v string) *GetAppPublishStatusResponseBodyModule {
	s.ErrorStep = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetErrorStepCode(v string) *GetAppPublishStatusResponseBodyModule {
	s.ErrorStepCode = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetIsFinish(v bool) *GetAppPublishStatusResponseBodyModule {
	s.IsFinish = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetIsSuccess(v bool) *GetAppPublishStatusResponseBodyModule {
	s.IsSuccess = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetMsg(v string) *GetAppPublishStatusResponseBodyModule {
	s.Msg = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetOrderType(v string) *GetAppPublishStatusResponseBodyModule {
	s.OrderType = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetOrderTypeCode(v string) *GetAppPublishStatusResponseBodyModule {
	s.OrderTypeCode = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPercent(v int32) *GetAppPublishStatusResponseBodyModule {
	s.Percent = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPlatformAppid(v string) *GetAppPublishStatusResponseBodyModule {
	s.PlatformAppid = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPluginDeclarationHash(v string) *GetAppPublishStatusResponseBodyModule {
	s.PluginDeclarationHash = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPluginState(v string) *GetAppPublishStatusResponseBodyModule {
	s.PluginState = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPrivacyDraftId(v string) *GetAppPublishStatusResponseBodyModule {
	s.PrivacyDraftId = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPrivacyRevision(v string) *GetAppPublishStatusResponseBodyModule {
	s.PrivacyRevision = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPublishDiagnostics(v string) *GetAppPublishStatusResponseBodyModule {
	s.PublishDiagnostics = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPublishEnv(v string) *GetAppPublishStatusResponseBodyModule {
	s.PublishEnv = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPublishNumber(v string) *GetAppPublishStatusResponseBodyModule {
	s.PublishNumber = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPublishOrderId(v int64) *GetAppPublishStatusResponseBodyModule {
	s.PublishOrderId = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetPublishTime(v string) *GetAppPublishStatusResponseBodyModule {
	s.PublishTime = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetReadbackStatus(v string) *GetAppPublishStatusResponseBodyModule {
	s.ReadbackStatus = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetSiteId(v string) *GetAppPublishStatusResponseBodyModule {
	s.SiteId = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetStepCodes(v []*string) *GetAppPublishStatusResponseBodyModule {
	s.StepCodes = v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetSteps(v []*string) *GetAppPublishStatusResponseBodyModule {
	s.Steps = v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetSubchannel(v string) *GetAppPublishStatusResponseBodyModule {
	s.Subchannel = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetSubmitIntentStatus(v string) *GetAppPublishStatusResponseBodyModule {
	s.SubmitIntentStatus = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetUpdatedAt(v int64) *GetAppPublishStatusResponseBodyModule {
	s.UpdatedAt = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetUploadAttemptId(v string) *GetAppPublishStatusResponseBodyModule {
	s.UploadAttemptId = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetUploadLeaseState(v string) *GetAppPublishStatusResponseBodyModule {
	s.UploadLeaseState = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetUploadSequence(v int64) *GetAppPublishStatusResponseBodyModule {
	s.UploadSequence = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) SetUploadTicketState(v string) *GetAppPublishStatusResponseBodyModule {
	s.UploadTicketState = &v
	return s
}

func (s *GetAppPublishStatusResponseBodyModule) Validate() error {
	return dara.Validate(s)
}
