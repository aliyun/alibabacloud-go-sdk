// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetContextDatabaseSyncConnectionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetContextDatabaseSyncConnectionResponseBody
	GetCode() *string
	SetData(v *GetContextDatabaseSyncConnectionResponseBodyData) *GetContextDatabaseSyncConnectionResponseBody
	GetData() *GetContextDatabaseSyncConnectionResponseBodyData
	SetHttpStatusCode(v int64) *GetContextDatabaseSyncConnectionResponseBody
	GetHttpStatusCode() *int64
	SetMessage(v string) *GetContextDatabaseSyncConnectionResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetContextDatabaseSyncConnectionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetContextDatabaseSyncConnectionResponseBody
	GetSuccess() *bool
}

type GetContextDatabaseSyncConnectionResponseBody struct {
	// The error code.
	//
	// example:
	//
	// Sample value
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data *GetContextDatabaseSyncConnectionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 1
	HttpStatusCode *int64 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message.
	//
	// example:
	//
	// Sample value
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// id-001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetContextDatabaseSyncConnectionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetContextDatabaseSyncConnectionResponseBody) GoString() string {
	return s.String()
}

func (s *GetContextDatabaseSyncConnectionResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetContextDatabaseSyncConnectionResponseBody) GetData() *GetContextDatabaseSyncConnectionResponseBodyData {
	return s.Data
}

func (s *GetContextDatabaseSyncConnectionResponseBody) GetHttpStatusCode() *int64 {
	return s.HttpStatusCode
}

func (s *GetContextDatabaseSyncConnectionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetContextDatabaseSyncConnectionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetContextDatabaseSyncConnectionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetContextDatabaseSyncConnectionResponseBody) SetCode(v string) *GetContextDatabaseSyncConnectionResponseBody {
	s.Code = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBody) SetData(v *GetContextDatabaseSyncConnectionResponseBodyData) *GetContextDatabaseSyncConnectionResponseBody {
	s.Data = v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBody) SetHttpStatusCode(v int64) *GetContextDatabaseSyncConnectionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBody) SetMessage(v string) *GetContextDatabaseSyncConnectionResponseBody {
	s.Message = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBody) SetRequestId(v string) *GetContextDatabaseSyncConnectionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBody) SetSuccess(v bool) *GetContextDatabaseSyncConnectionResponseBody {
	s.Success = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetContextDatabaseSyncConnectionResponseBodyData struct {
	// The authorization method. Valid values: app, pasted-url, static-secret, and none.
	//
	// example:
	//
	// app
	AuthKind *string `json:"AuthKind,omitempty" xml:"AuthKind,omitempty"`
	// The authorization status.
	//
	// example:
	//
	// ready
	AuthState *string `json:"AuthState,omitempty" xml:"AuthState,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-09-23T10:00:00+08:00
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The display name.
	//
	// example:
	//
	// R&D team DingTalk data source
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The outbound whitelist for the connection, which includes the origin of SourceDomain. This value is null if it is not configured.
	EgressAllowlist []*string `json:"EgressAllowlist,omitempty" xml:"EgressAllowlist,omitempty" type:"Repeated"`
	// The connection ID, which is a system-generated UUID.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The plugin ID.
	//
	// example:
	//
	// dingtalk
	PluginId *string `json:"PluginId,omitempty" xml:"PluginId,omitempty"`
	// The remediation suggestion.
	//
	// example:
	//
	// Re-authorize the data source
	Remediation *string `json:"Remediation,omitempty" xml:"Remediation,omitempty"`
	// The authorization scope report.
	//
	// example:
	//
	// {}
	ScopeReport map[string]interface{} `json:"ScopeReport,omitempty" xml:"ScopeReport,omitempty"`
	// The credential fingerprint.
	//
	// example:
	//
	// sha256:4b3b7b2e5f6a1c9d8e0f1234567890abcdef1234567890abcdef1234567890ab
	SecretFingerprint *string `json:"SecretFingerprint,omitempty" xml:"SecretFingerprint,omitempty"`
	// The credential update time.
	//
	// example:
	//
	// 2026-09-23T10:00:00+08:00
	SecretUpdatedAt *string `json:"SecretUpdatedAt,omitempty" xml:"SecretUpdatedAt,omitempty"`
	// The base URL of the privately deployed instance. This value is null for cloud plugins or when it is not configured.
	//
	// example:
	//
	// https://kb.example.com/wiki
	SourceDomain *string `json:"SourceDomain,omitempty" xml:"SourceDomain,omitempty"`
	// The update time.
	//
	// example:
	//
	// 2026-09-23T10:00:00+08:00
	UpdatedAt *string `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
	// The verification time.
	//
	// example:
	//
	// 2026-09-23T10:00:00+08:00
	VerifiedAt *string `json:"VerifiedAt,omitempty" xml:"VerifiedAt,omitempty"`
}

func (s GetContextDatabaseSyncConnectionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetContextDatabaseSyncConnectionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetAuthKind() *string {
	return s.AuthKind
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetAuthState() *string {
	return s.AuthState
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetEgressAllowlist() []*string {
	return s.EgressAllowlist
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetId() *string {
	return s.Id
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetPluginId() *string {
	return s.PluginId
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetRemediation() *string {
	return s.Remediation
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetScopeReport() map[string]interface{} {
	return s.ScopeReport
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetSecretFingerprint() *string {
	return s.SecretFingerprint
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetSecretUpdatedAt() *string {
	return s.SecretUpdatedAt
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetSourceDomain() *string {
	return s.SourceDomain
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) GetVerifiedAt() *string {
	return s.VerifiedAt
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetAuthKind(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.AuthKind = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetAuthState(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.AuthState = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetCreatedAt(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetDisplayName(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.DisplayName = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetEgressAllowlist(v []*string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.EgressAllowlist = v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetId(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetPluginId(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.PluginId = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetRemediation(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.Remediation = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetScopeReport(v map[string]interface{}) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.ScopeReport = v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetSecretFingerprint(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.SecretFingerprint = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetSecretUpdatedAt(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.SecretUpdatedAt = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetSourceDomain(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.SourceDomain = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetUpdatedAt(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) SetVerifiedAt(v string) *GetContextDatabaseSyncConnectionResponseBodyData {
	s.VerifiedAt = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
