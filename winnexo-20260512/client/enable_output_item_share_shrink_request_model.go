// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableOutputItemShareShrinkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAppToken(v string) *EnableOutputItemShareShrinkRequest
  GetAppToken() *string 
  SetOpsUserCode(v string) *EnableOutputItemShareShrinkRequest
  GetOpsUserCode() *string 
  SetOpsUserId(v string) *EnableOutputItemShareShrinkRequest
  GetOpsUserId() *string 
  SetOutputItemId(v string) *EnableOutputItemShareShrinkRequest
  GetOutputItemId() *string 
  SetOutputItemName(v string) *EnableOutputItemShareShrinkRequest
  GetOutputItemName() *string 
  SetSessionId(v string) *EnableOutputItemShareShrinkRequest
  GetSessionId() *string 
  SetShareAccessType(v string) *EnableOutputItemShareShrinkRequest
  GetShareAccessType() *string 
  SetShareUserGroupIdsShrink(v string) *EnableOutputItemShareShrinkRequest
  GetShareUserGroupIdsShrink() *string 
  SetShareUserIdsShrink(v string) *EnableOutputItemShareShrinkRequest
  GetShareUserIdsShrink() *string 
  SetTenantId(v string) *EnableOutputItemShareShrinkRequest
  GetTenantId() *string 
}

type EnableOutputItemShareShrinkRequest struct {
  // The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
  // 
  // example:
  // 
  // wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
  AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
  // The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
  // 
  // example:
  // 
  // alice
  OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
  // The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
  // 
  // example:
  // 
  // 10001
  OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
  // The output item ID.
  // 
  // example:
  // 
  // exampleOutputItemId
  OutputItemId *string `json:"outputItemId,omitempty" xml:"outputItemId,omitempty"`
  // The output item name. This parameter must be used together with sessionId. If multiple output items share the same name, the request is rejected and a prompt is returned to use outputItemId instead.
  // 
  // example:
  // 
  // Quarterly Review.pptx
  OutputItemName *string `json:"outputItemName,omitempty" xml:"outputItemName,omitempty"`
  // The session ID used for exact filtering. The length is 1 to 128 characters. This parameter applies to common sessions, skill sessions, and the executionId of task executions.
  // 
  // example:
  // 
  // exampleSessionId
  SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
  // The sharing scope. Valid values: PUBLIC (accessible to all users) and SPECIFIED (accessible to specified users or user groups).
  // 
  // example:
  // 
  // PUBLIC
  ShareAccessType *string `json:"shareAccessType,omitempty" xml:"shareAccessType,omitempty"`
  // The list of user group IDs for the specified scope.
  // 
  // example:
  // 
  // ["group-1"]
  ShareUserGroupIdsShrink *string `json:"shareUserGroupIds,omitempty" xml:"shareUserGroupIds,omitempty"`
  // The list of platform user IDs for the specified scope.
  // 
  // example:
  // 
  // [10001]
  ShareUserIdsShrink *string `json:"shareUserIds,omitempty" xml:"shareUserIds,omitempty"`
  // The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
  // 
  // example:
  // 
  // 10000
  TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s EnableOutputItemShareShrinkRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableOutputItemShareShrinkRequest) GoString() string {
  return s.String()
}

func (s *EnableOutputItemShareShrinkRequest) GetAppToken() *string  {
  return s.AppToken
}

func (s *EnableOutputItemShareShrinkRequest) GetOpsUserCode() *string  {
  return s.OpsUserCode
}

func (s *EnableOutputItemShareShrinkRequest) GetOpsUserId() *string  {
  return s.OpsUserId
}

func (s *EnableOutputItemShareShrinkRequest) GetOutputItemId() *string  {
  return s.OutputItemId
}

func (s *EnableOutputItemShareShrinkRequest) GetOutputItemName() *string  {
  return s.OutputItemName
}

func (s *EnableOutputItemShareShrinkRequest) GetSessionId() *string  {
  return s.SessionId
}

func (s *EnableOutputItemShareShrinkRequest) GetShareAccessType() *string  {
  return s.ShareAccessType
}

func (s *EnableOutputItemShareShrinkRequest) GetShareUserGroupIdsShrink() *string  {
  return s.ShareUserGroupIdsShrink
}

func (s *EnableOutputItemShareShrinkRequest) GetShareUserIdsShrink() *string  {
  return s.ShareUserIdsShrink
}

func (s *EnableOutputItemShareShrinkRequest) GetTenantId() *string  {
  return s.TenantId
}

func (s *EnableOutputItemShareShrinkRequest) SetAppToken(v string) *EnableOutputItemShareShrinkRequest {
  s.AppToken = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetOpsUserCode(v string) *EnableOutputItemShareShrinkRequest {
  s.OpsUserCode = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetOpsUserId(v string) *EnableOutputItemShareShrinkRequest {
  s.OpsUserId = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetOutputItemId(v string) *EnableOutputItemShareShrinkRequest {
  s.OutputItemId = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetOutputItemName(v string) *EnableOutputItemShareShrinkRequest {
  s.OutputItemName = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetSessionId(v string) *EnableOutputItemShareShrinkRequest {
  s.SessionId = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetShareAccessType(v string) *EnableOutputItemShareShrinkRequest {
  s.ShareAccessType = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetShareUserGroupIdsShrink(v string) *EnableOutputItemShareShrinkRequest {
  s.ShareUserGroupIdsShrink = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetShareUserIdsShrink(v string) *EnableOutputItemShareShrinkRequest {
  s.ShareUserIdsShrink = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) SetTenantId(v string) *EnableOutputItemShareShrinkRequest {
  s.TenantId = &v
  return s
}

func (s *EnableOutputItemShareShrinkRequest) Validate() error {
  return dara.Validate(s)
}

