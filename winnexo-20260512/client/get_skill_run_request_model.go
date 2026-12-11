// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSkillRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetSkillRunRequest
	GetAppToken() *string
	SetIncludeLogs(v bool) *GetSkillRunRequest
	GetIncludeLogs() *bool
	SetOpsUserCode(v string) *GetSkillRunRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetSkillRunRequest
	GetOpsUserId() *string
	SetRunId(v string) *GetSkillRunRequest
	GetRunId() *string
	SetTenantId(v string) *GetSkillRunRequest
	GetTenantId() *string
}

type GetSkillRunRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// Specifies whether to include execution logs. Default value: false. Enable this parameter only for troubleshooting.
	//
	// example:
	//
	// false
	IncludeLogs *bool `json:"includeLogs,omitempty" xml:"includeLogs,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The evaluation run ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleRunId
	RunId *string `json:"runId,omitempty" xml:"runId,omitempty"`
	// The ID of the tenant to which the task belongs.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetSkillRunRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSkillRunRequest) GoString() string {
	return s.String()
}

func (s *GetSkillRunRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetSkillRunRequest) GetIncludeLogs() *bool {
	return s.IncludeLogs
}

func (s *GetSkillRunRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetSkillRunRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetSkillRunRequest) GetRunId() *string {
	return s.RunId
}

func (s *GetSkillRunRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetSkillRunRequest) SetAppToken(v string) *GetSkillRunRequest {
	s.AppToken = &v
	return s
}

func (s *GetSkillRunRequest) SetIncludeLogs(v bool) *GetSkillRunRequest {
	s.IncludeLogs = &v
	return s
}

func (s *GetSkillRunRequest) SetOpsUserCode(v string) *GetSkillRunRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetSkillRunRequest) SetOpsUserId(v string) *GetSkillRunRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetSkillRunRequest) SetRunId(v string) *GetSkillRunRequest {
	s.RunId = &v
	return s
}

func (s *GetSkillRunRequest) SetTenantId(v string) *GetSkillRunRequest {
	s.TenantId = &v
	return s
}

func (s *GetSkillRunRequest) Validate() error {
	return dara.Validate(s)
}
