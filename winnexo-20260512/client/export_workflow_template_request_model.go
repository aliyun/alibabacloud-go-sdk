// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportWorkflowTemplateRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAppToken(v string) *ExportWorkflowTemplateRequest
  GetAppToken() *string 
  SetCollaborationGroupId(v string) *ExportWorkflowTemplateRequest
  GetCollaborationGroupId() *string 
  SetOpsUserCode(v string) *ExportWorkflowTemplateRequest
  GetOpsUserCode() *string 
  SetOpsUserId(v string) *ExportWorkflowTemplateRequest
  GetOpsUserId() *string 
  SetTemplateId(v string) *ExportWorkflowTemplateRequest
  GetTemplateId() *string 
  SetTenantId(v string) *ExportWorkflowTemplateRequest
  GetTenantId() *string 
  SetVersion(v string) *ExportWorkflowTemplateRequest
  GetVersion() *string 
}

type ExportWorkflowTemplateRequest struct {
  // The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
  // 
  // example:
  // 
  // wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
  AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
  // The ID of the collaboration space.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // cg_9401
  CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
  // The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
  // 
  // example:
  // 
  // alice
  OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
  // The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
  // 
  // example:
  // 
  // 10001
  OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
  // The ID of the template.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // tpl_9401
  TemplateId *string `json:"templateId,omitempty" xml:"templateId,omitempty"`
  // The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
  // 
  // example:
  // 
  // 10000
  TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
  // The version number of the template to export. The format is a lowercase v followed by a positive integer, such as v1. If not specified, the active version is used. If no active version exists, the latest version is used.
  // 
  // example:
  // 
  // v1
  Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ExportWorkflowTemplateRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportWorkflowTemplateRequest) GoString() string {
  return s.String()
}

func (s *ExportWorkflowTemplateRequest) GetAppToken() *string  {
  return s.AppToken
}

func (s *ExportWorkflowTemplateRequest) GetCollaborationGroupId() *string  {
  return s.CollaborationGroupId
}

func (s *ExportWorkflowTemplateRequest) GetOpsUserCode() *string  {
  return s.OpsUserCode
}

func (s *ExportWorkflowTemplateRequest) GetOpsUserId() *string  {
  return s.OpsUserId
}

func (s *ExportWorkflowTemplateRequest) GetTemplateId() *string  {
  return s.TemplateId
}

func (s *ExportWorkflowTemplateRequest) GetTenantId() *string  {
  return s.TenantId
}

func (s *ExportWorkflowTemplateRequest) GetVersion() *string  {
  return s.Version
}

func (s *ExportWorkflowTemplateRequest) SetAppToken(v string) *ExportWorkflowTemplateRequest {
  s.AppToken = &v
  return s
}

func (s *ExportWorkflowTemplateRequest) SetCollaborationGroupId(v string) *ExportWorkflowTemplateRequest {
  s.CollaborationGroupId = &v
  return s
}

func (s *ExportWorkflowTemplateRequest) SetOpsUserCode(v string) *ExportWorkflowTemplateRequest {
  s.OpsUserCode = &v
  return s
}

func (s *ExportWorkflowTemplateRequest) SetOpsUserId(v string) *ExportWorkflowTemplateRequest {
  s.OpsUserId = &v
  return s
}

func (s *ExportWorkflowTemplateRequest) SetTemplateId(v string) *ExportWorkflowTemplateRequest {
  s.TemplateId = &v
  return s
}

func (s *ExportWorkflowTemplateRequest) SetTenantId(v string) *ExportWorkflowTemplateRequest {
  s.TenantId = &v
  return s
}

func (s *ExportWorkflowTemplateRequest) SetVersion(v string) *ExportWorkflowTemplateRequest {
  s.Version = &v
  return s
}

func (s *ExportWorkflowTemplateRequest) Validate() error {
  return dara.Validate(s)
}

