// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCloudPermissionTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApprovalExemptStatus(v string) *ListCloudPermissionTemplatesRequest
	GetApprovalExemptStatus() *string
	SetCloudAccountId(v string) *ListCloudPermissionTemplatesRequest
	GetCloudAccountId() *string
	SetCloudPermissionTemplateNamePrefix(v string) *ListCloudPermissionTemplatesRequest
	GetCloudPermissionTemplateNamePrefix() *string
	SetCloudPermissionTemplateSharingMode(v string) *ListCloudPermissionTemplatesRequest
	GetCloudPermissionTemplateSharingMode() *string
	SetCloudPermissionTemplateUsageType(v string) *ListCloudPermissionTemplatesRequest
	GetCloudPermissionTemplateUsageType() *string
	SetCreatorType(v string) *ListCloudPermissionTemplatesRequest
	GetCreatorType() *string
	SetInstanceId(v string) *ListCloudPermissionTemplatesRequest
	GetInstanceId() *string
	SetMaxResults(v int64) *ListCloudPermissionTemplatesRequest
	GetMaxResults() *int64
	SetNextToken(v string) *ListCloudPermissionTemplatesRequest
	GetNextToken() *string
	SetStatus(v string) *ListCloudPermissionTemplatesRequest
	GetStatus() *string
}

type ListCloudPermissionTemplatesRequest struct {
	// The approval exemption status. Valid values: enabled and disabled. If this parameter is not specified, this condition is not applied and is intersected with other conditions.
	//
	// example:
	//
	// enabled
	ApprovalExemptStatus *string `json:"ApprovalExemptStatus,omitempty" xml:"ApprovalExemptStatus,omitempty"`
	// The ID of the cloud account.
	//
	// This parameter is required.
	//
	// example:
	//
	// ca_01kmegjc11qa1txxxxx
	CloudAccountId *string `json:"CloudAccountId,omitempty" xml:"CloudAccountId,omitempty"`
	// The prefix of the template name used for matching.
	//
	// example:
	//
	// AdminAccess
	CloudPermissionTemplateNamePrefix *string `json:"CloudPermissionTemplateNamePrefix,omitempty" xml:"CloudPermissionTemplateNamePrefix,omitempty"`
	// The sharing mode of the permission template used for filtering. Valid values: shared and exclusive. If this parameter is not specified, no filtering is applied.
	//
	// example:
	//
	// shared
	CloudPermissionTemplateSharingMode *string `json:"CloudPermissionTemplateSharingMode,omitempty" xml:"CloudPermissionTemplateSharingMode,omitempty"`
	// The usage type of the permission template used for filtering. Valid values: user (privilege escalation for human users) and application (privilege escalation for M2M applications).
	//
	// example:
	//
	// user
	CloudPermissionTemplateUsageType *string `json:"CloudPermissionTemplateUsageType,omitempty" xml:"CloudPermissionTemplateUsageType,omitempty"`
	// The creator type used for filtering. Valid values: idaas_admin and idaas_user.
	//
	// example:
	//
	// idaas_user
	CreatorType *string `json:"CreatorType,omitempty" xml:"CreatorType,omitempty"`
	// The ID of the IDaaS EIAM instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// idaas_ue2jvisn35ea5lmthk267xxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of entries to return on each page in a paged query. This parameter is used for paging. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Set this parameter to the value of NextToken returned from the previous API call.
	//
	// example:
	//
	// NTxxxxxexample
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The status of the permission template. Valid values: initializing, init_failed, enabled, disabled, and updating. If this parameter is not specified, this condition is not applied and is intersected with other conditions.
	//
	// example:
	//
	// initializing
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListCloudPermissionTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCloudPermissionTemplatesRequest) GoString() string {
	return s.String()
}

func (s *ListCloudPermissionTemplatesRequest) GetApprovalExemptStatus() *string {
	return s.ApprovalExemptStatus
}

func (s *ListCloudPermissionTemplatesRequest) GetCloudAccountId() *string {
	return s.CloudAccountId
}

func (s *ListCloudPermissionTemplatesRequest) GetCloudPermissionTemplateNamePrefix() *string {
	return s.CloudPermissionTemplateNamePrefix
}

func (s *ListCloudPermissionTemplatesRequest) GetCloudPermissionTemplateSharingMode() *string {
	return s.CloudPermissionTemplateSharingMode
}

func (s *ListCloudPermissionTemplatesRequest) GetCloudPermissionTemplateUsageType() *string {
	return s.CloudPermissionTemplateUsageType
}

func (s *ListCloudPermissionTemplatesRequest) GetCreatorType() *string {
	return s.CreatorType
}

func (s *ListCloudPermissionTemplatesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListCloudPermissionTemplatesRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListCloudPermissionTemplatesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListCloudPermissionTemplatesRequest) GetStatus() *string {
	return s.Status
}

func (s *ListCloudPermissionTemplatesRequest) SetApprovalExemptStatus(v string) *ListCloudPermissionTemplatesRequest {
	s.ApprovalExemptStatus = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetCloudAccountId(v string) *ListCloudPermissionTemplatesRequest {
	s.CloudAccountId = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetCloudPermissionTemplateNamePrefix(v string) *ListCloudPermissionTemplatesRequest {
	s.CloudPermissionTemplateNamePrefix = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetCloudPermissionTemplateSharingMode(v string) *ListCloudPermissionTemplatesRequest {
	s.CloudPermissionTemplateSharingMode = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetCloudPermissionTemplateUsageType(v string) *ListCloudPermissionTemplatesRequest {
	s.CloudPermissionTemplateUsageType = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetCreatorType(v string) *ListCloudPermissionTemplatesRequest {
	s.CreatorType = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetInstanceId(v string) *ListCloudPermissionTemplatesRequest {
	s.InstanceId = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetMaxResults(v int64) *ListCloudPermissionTemplatesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetNextToken(v string) *ListCloudPermissionTemplatesRequest {
	s.NextToken = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) SetStatus(v string) *ListCloudPermissionTemplatesRequest {
	s.Status = &v
	return s
}

func (s *ListCloudPermissionTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
