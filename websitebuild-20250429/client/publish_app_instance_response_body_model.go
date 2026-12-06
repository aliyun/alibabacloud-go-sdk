// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishAppInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *PublishAppInstanceResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *PublishAppInstanceResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *PublishAppInstanceResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *PublishAppInstanceResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *PublishAppInstanceResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *PublishAppInstanceResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *PublishAppInstanceResponseBodyModule) *PublishAppInstanceResponseBody
	GetModule() *PublishAppInstanceResponseBodyModule
	SetRequestId(v string) *PublishAppInstanceResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *PublishAppInstanceResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *PublishAppInstanceResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *PublishAppInstanceResponseBody
	GetSynchro() *bool
}

type PublishAppInstanceResponseBody struct {
	// The access denied details.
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
	// The application name.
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
	// The dynamic message. This parameter is not used and can be ignored.
	//
	// example:
	//
	// SYSTEM_ERROR
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The returned error parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The response data.
	Module *PublishAppInstanceResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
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

func (s PublishAppInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PublishAppInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *PublishAppInstanceResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *PublishAppInstanceResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *PublishAppInstanceResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *PublishAppInstanceResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *PublishAppInstanceResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *PublishAppInstanceResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *PublishAppInstanceResponseBody) GetModule() *PublishAppInstanceResponseBodyModule {
	return s.Module
}

func (s *PublishAppInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PublishAppInstanceResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *PublishAppInstanceResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *PublishAppInstanceResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *PublishAppInstanceResponseBody) SetAccessDeniedDetail(v string) *PublishAppInstanceResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *PublishAppInstanceResponseBody) SetAllowRetry(v bool) *PublishAppInstanceResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *PublishAppInstanceResponseBody) SetAppName(v string) *PublishAppInstanceResponseBody {
	s.AppName = &v
	return s
}

func (s *PublishAppInstanceResponseBody) SetDynamicCode(v string) *PublishAppInstanceResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *PublishAppInstanceResponseBody) SetDynamicMessage(v string) *PublishAppInstanceResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *PublishAppInstanceResponseBody) SetErrorArgs(v []interface{}) *PublishAppInstanceResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *PublishAppInstanceResponseBody) SetModule(v *PublishAppInstanceResponseBodyModule) *PublishAppInstanceResponseBody {
	s.Module = v
	return s
}

func (s *PublishAppInstanceResponseBody) SetRequestId(v string) *PublishAppInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *PublishAppInstanceResponseBody) SetRootErrorCode(v string) *PublishAppInstanceResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *PublishAppInstanceResponseBody) SetRootErrorMsg(v string) *PublishAppInstanceResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *PublishAppInstanceResponseBody) SetSynchro(v bool) *PublishAppInstanceResponseBody {
	s.Synchro = &v
	return s
}

func (s *PublishAppInstanceResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PublishAppInstanceResponseBodyModule struct {
	// The SHA-256 digest of the build artifact for this release. The value starts with sha256:.
	//
	// example:
	//
	// sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	ArtifactDigest *string `json:"ArtifactDigest,omitempty" xml:"ArtifactDigest,omitempty"`
	// The audit order ID returned after WeChat accepts the submission for this candidate. This field is returned as a string.
	//
	// example:
	//
	// 123456789
	AuditId *string `json:"AuditId,omitempty" xml:"AuditId,omitempty"`
	// The ID of the WeChat mini program candidate version bound to the publish order.
	//
	// example:
	//
	// cand-123e4567-e89b-42d3-a456-426614174000
	CandidateId *string `json:"CandidateId,omitempty" xml:"CandidateId,omitempty"`
	// The current status of the candidate version. PENDING_CONFIRMATION indicates that the version is prepared and pending user confirmation.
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
	// The WeChat mini program AppID bound to this release.
	//
	// example:
	//
	// wx0000000000000000
	PlatformAppid *string `json:"PlatformAppid,omitempty" xml:"PlatformAppid,omitempty"`
	// The plugin declaration fingerprint of this candidate, used to verify whether the declarations remain consistent upon confirmation.
	//
	// example:
	//
	// sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc
	PluginDeclarationHash *string `json:"PluginDeclarationHash,omitempty" xml:"PluginDeclarationHash,omitempty"`
	// The plugin declaration detection status of this artifact. NO_PLUGINS_CONFIRMED indicates that the detection is complete and no plugin declarations are found.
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
	// The version check value of the current privacy statement, used to verify whether the corresponding privacy statement has changed upon confirmation.
	//
	// example:
	//
	// sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
	PrivacyRevision *string `json:"PrivacyRevision,omitempty" xml:"PrivacyRevision,omitempty"`
	// The publish environment. PREVIEW indicates the WeChat trial version, and PROD indicates the official release.
	//
	// example:
	//
	// PROD
	PublishEnv *string `json:"PublishEnv,omitempty" xml:"PublishEnv,omitempty"`
	// The version number used for this publish task.
	//
	// example:
	//
	// v1.0.0
	PublishNumber *string `json:"PublishNumber,omitempty" xml:"PublishNumber,omitempty"`
	// The publish order ID.
	//
	// example:
	//
	// 231
	PublishOrderId *int64 `json:"PublishOrderId,omitempty" xml:"PublishOrderId,omitempty"`
	// The readback status of the WeChat privacy statement. READY indicates that the readback is ready.
	//
	// example:
	//
	// READY
	ReadbackStatus *string `json:"ReadbackStatus,omitempty" xml:"ReadbackStatus,omitempty"`
	// The processing status of the submission intent. SUBMITTED indicates that WeChat has accepted the submission for review.
	//
	// example:
	//
	// SUBMITTED
	SubmitIntentStatus *string `json:"SubmitIntentStatus,omitempty" xml:"SubmitIntentStatus,omitempty"`
	// The last update time of the publish status, in UNIX timestamp format and measured in milliseconds.
	//
	// example:
	//
	// 1795363200000
	UpdatedAt *int64 `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
	// The sequence number of uploads for the same WeChat mini program, used to verify the upload corresponding to this candidate.
	//
	// example:
	//
	// 1
	UploadSequence *int64 `json:"UploadSequence,omitempty" xml:"UploadSequence,omitempty"`
}

func (s PublishAppInstanceResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s PublishAppInstanceResponseBodyModule) GoString() string {
	return s.String()
}

func (s *PublishAppInstanceResponseBodyModule) GetArtifactDigest() *string {
	return s.ArtifactDigest
}

func (s *PublishAppInstanceResponseBodyModule) GetAuditId() *string {
	return s.AuditId
}

func (s *PublishAppInstanceResponseBodyModule) GetCandidateId() *string {
	return s.CandidateId
}

func (s *PublishAppInstanceResponseBodyModule) GetCandidateStatus() *string {
	return s.CandidateStatus
}

func (s *PublishAppInstanceResponseBodyModule) GetCommitHash() *string {
	return s.CommitHash
}

func (s *PublishAppInstanceResponseBodyModule) GetPlatformAppid() *string {
	return s.PlatformAppid
}

func (s *PublishAppInstanceResponseBodyModule) GetPluginDeclarationHash() *string {
	return s.PluginDeclarationHash
}

func (s *PublishAppInstanceResponseBodyModule) GetPluginState() *string {
	return s.PluginState
}

func (s *PublishAppInstanceResponseBodyModule) GetPrivacyDraftId() *string {
	return s.PrivacyDraftId
}

func (s *PublishAppInstanceResponseBodyModule) GetPrivacyRevision() *string {
	return s.PrivacyRevision
}

func (s *PublishAppInstanceResponseBodyModule) GetPublishEnv() *string {
	return s.PublishEnv
}

func (s *PublishAppInstanceResponseBodyModule) GetPublishNumber() *string {
	return s.PublishNumber
}

func (s *PublishAppInstanceResponseBodyModule) GetPublishOrderId() *int64 {
	return s.PublishOrderId
}

func (s *PublishAppInstanceResponseBodyModule) GetReadbackStatus() *string {
	return s.ReadbackStatus
}

func (s *PublishAppInstanceResponseBodyModule) GetSubmitIntentStatus() *string {
	return s.SubmitIntentStatus
}

func (s *PublishAppInstanceResponseBodyModule) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *PublishAppInstanceResponseBodyModule) GetUploadSequence() *int64 {
	return s.UploadSequence
}

func (s *PublishAppInstanceResponseBodyModule) SetArtifactDigest(v string) *PublishAppInstanceResponseBodyModule {
	s.ArtifactDigest = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetAuditId(v string) *PublishAppInstanceResponseBodyModule {
	s.AuditId = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetCandidateId(v string) *PublishAppInstanceResponseBodyModule {
	s.CandidateId = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetCandidateStatus(v string) *PublishAppInstanceResponseBodyModule {
	s.CandidateStatus = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetCommitHash(v string) *PublishAppInstanceResponseBodyModule {
	s.CommitHash = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetPlatformAppid(v string) *PublishAppInstanceResponseBodyModule {
	s.PlatformAppid = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetPluginDeclarationHash(v string) *PublishAppInstanceResponseBodyModule {
	s.PluginDeclarationHash = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetPluginState(v string) *PublishAppInstanceResponseBodyModule {
	s.PluginState = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetPrivacyDraftId(v string) *PublishAppInstanceResponseBodyModule {
	s.PrivacyDraftId = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetPrivacyRevision(v string) *PublishAppInstanceResponseBodyModule {
	s.PrivacyRevision = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetPublishEnv(v string) *PublishAppInstanceResponseBodyModule {
	s.PublishEnv = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetPublishNumber(v string) *PublishAppInstanceResponseBodyModule {
	s.PublishNumber = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetPublishOrderId(v int64) *PublishAppInstanceResponseBodyModule {
	s.PublishOrderId = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetReadbackStatus(v string) *PublishAppInstanceResponseBodyModule {
	s.ReadbackStatus = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetSubmitIntentStatus(v string) *PublishAppInstanceResponseBodyModule {
	s.SubmitIntentStatus = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetUpdatedAt(v int64) *PublishAppInstanceResponseBodyModule {
	s.UpdatedAt = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) SetUploadSequence(v int64) *PublishAppInstanceResponseBodyModule {
	s.UploadSequence = &v
	return s
}

func (s *PublishAppInstanceResponseBodyModule) Validate() error {
	return dara.Validate(s)
}
