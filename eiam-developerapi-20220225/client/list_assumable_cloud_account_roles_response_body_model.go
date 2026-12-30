// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssumableCloudAccountRolesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEntities(v []*ListAssumableCloudAccountRolesResponseBodyEntities) *ListAssumableCloudAccountRolesResponseBody
	GetEntities() []*ListAssumableCloudAccountRolesResponseBodyEntities
	SetMaxResults(v int64) *ListAssumableCloudAccountRolesResponseBody
	GetMaxResults() *int64
	SetNextToken(v string) *ListAssumableCloudAccountRolesResponseBody
	GetNextToken() *string
	SetTotalCount(v int64) *ListAssumableCloudAccountRolesResponseBody
	GetTotalCount() *int64
}

type ListAssumableCloudAccountRolesResponseBody struct {
	// The list of cloud roles on the current page. An empty array is returned if no matching roles are found.
	Entities []*ListAssumableCloudAccountRolesResponseBodyEntities `json:"entities,omitempty" xml:"entities,omitempty" type:"Repeated"`
	// The maximum number of roles to return per page. The actual number of roles returned on the current page is subject to the length of entities.
	//
	// example:
	//
	// 2
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. If this field is empty or not returned, it indicates that the last page has been reached.
	//
	// example:
	//
	// NTxxxxxexample
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The total number of records that meet the query conditions. For merged queries, this is the number of deduplicated roles.
	//
	// example:
	//
	// 2
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAssumableCloudAccountRolesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAssumableCloudAccountRolesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAssumableCloudAccountRolesResponseBody) GetEntities() []*ListAssumableCloudAccountRolesResponseBodyEntities {
	return s.Entities
}

func (s *ListAssumableCloudAccountRolesResponseBody) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListAssumableCloudAccountRolesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAssumableCloudAccountRolesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAssumableCloudAccountRolesResponseBody) SetEntities(v []*ListAssumableCloudAccountRolesResponseBodyEntities) *ListAssumableCloudAccountRolesResponseBody {
	s.Entities = v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBody) SetMaxResults(v int64) *ListAssumableCloudAccountRolesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBody) SetNextToken(v string) *ListAssumableCloudAccountRolesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBody) SetTotalCount(v int64) *ListAssumableCloudAccountRolesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBody) Validate() error {
	if s.Entities != nil {
		for _, item := range s.Entities {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAssumableCloudAccountRolesResponseBodyEntities struct {
	// The description of the managed cloud account. This field is empty if the description is not configured or obtained.
	//
	// example:
	//
	// Cloud account for the production environment
	CloudAccountDescription *string `json:"cloudAccountDescription,omitempty" xml:"cloudAccountDescription,omitempty"`
	// The ID of the managed cloud account in IDaaS. This is different from the account identifier assigned by the cloud provider.
	//
	// example:
	//
	// ca_01kmegjc11qa1txxxxx
	CloudAccountId *string `json:"cloudAccountId,omitempty" xml:"cloudAccountId,omitempty"`
	// The name of the managed cloud account configured in IDaaS. This field is empty if the name is not obtained.
	//
	// example:
	//
	// Production account
	CloudAccountName *string `json:"cloudAccountName,omitempty" xml:"cloudAccountName,omitempty"`
	// The description of the cloud role itself, which is independent of the permission template description. This field is empty if the description is not configured or obtained.
	//
	// example:
	//
	// Read-only role for the production environment
	CloudAccountRoleDescription *string `json:"cloudAccountRoleDescription,omitempty" xml:"cloudAccountRoleDescription,omitempty"`
	// The unique identifier of the role on the cloud provider side. For Alibaba Cloud RAM roles, the role ARN is returned. Pass this value as is when exchanging for temporary access credentials.
	//
	// example:
	//
	// acs:ram::xxx:role/role-test
	CloudAccountRoleExternalId *string `json:"cloudAccountRoleExternalId,omitempty" xml:"cloudAccountRoleExternalId,omitempty"`
	// The ID of the cloud role in IDaaS. This field is used for deduplication during merged queries.
	//
	// example:
	//
	// carole_01kmek49aqxxxx
	CloudAccountRoleId *string `json:"cloudAccountRoleId,omitempty" xml:"cloudAccountRoleId,omitempty"`
	// The name of the cloud role.
	//
	// example:
	//
	// role-test
	CloudAccountRoleName *string `json:"cloudAccountRoleName,omitempty" xml:"cloudAccountRoleName,omitempty"`
	// The cloud provider to which the cloud account belongs. For example, alibaba_cloud indicates Alibaba Cloud, aws indicates AWS, and tencent_cloud indicates Tencent Cloud.
	//
	// example:
	//
	// alibaba_cloud
	CloudAccountVendorType *string `json:"cloudAccountVendorType,omitempty" xml:"cloudAccountVendorType,omitempty"`
	// The description of the permission template associated with the role. This field is empty if the description is not configured or obtained.
	//
	// example:
	//
	// Allows viewing production environment resources
	CloudPermissionTemplateDescription *string `json:"cloudPermissionTemplateDescription,omitempty" xml:"cloudPermissionTemplateDescription,omitempty"`
	// The ID of the permission template associated with the role. This field is empty if no template is associated or the association information is not obtained. An associated template does not mean that the current principal obtained authorization through this template.
	//
	// example:
	//
	// cpt_mkv7rgt4d7i4u7zqtzev2mxxxx
	CloudPermissionTemplateId *string `json:"cloudPermissionTemplateId,omitempty" xml:"cloudPermissionTemplateId,omitempty"`
	// The name of the permission template associated with the role. This field is empty if no template is associated or the name is not obtained.
	//
	// example:
	//
	// Read-only template
	CloudPermissionTemplateName *string `json:"cloudPermissionTemplateName,omitempty" xml:"cloudPermissionTemplateName,omitempty"`
	// Specifies whether the role is created by a permission template. true indicates that the role is created by a template, and false indicates that it is not. If this field is not returned or is empty, the creation method is unknown. This field cannot be used to determine how the current principal obtained the authorization.
	CreatedByPermissionTemplate *bool `json:"createdByPermissionTemplate,omitempty" xml:"createdByPermissionTemplate,omitempty"`
	// The status of the cloud role. enabled indicates that the role is enabled, and disabled indicates that the role is disabled. Disabled roles may appear in the list but cannot be used for credential exchange.
	//
	// example:
	//
	// enabled
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListAssumableCloudAccountRolesResponseBodyEntities) String() string {
	return dara.Prettify(s)
}

func (s ListAssumableCloudAccountRolesResponseBodyEntities) GoString() string {
	return s.String()
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudAccountDescription() *string {
	return s.CloudAccountDescription
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudAccountId() *string {
	return s.CloudAccountId
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudAccountName() *string {
	return s.CloudAccountName
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudAccountRoleDescription() *string {
	return s.CloudAccountRoleDescription
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudAccountRoleExternalId() *string {
	return s.CloudAccountRoleExternalId
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudAccountRoleId() *string {
	return s.CloudAccountRoleId
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudAccountRoleName() *string {
	return s.CloudAccountRoleName
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudAccountVendorType() *string {
	return s.CloudAccountVendorType
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudPermissionTemplateDescription() *string {
	return s.CloudPermissionTemplateDescription
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudPermissionTemplateId() *string {
	return s.CloudPermissionTemplateId
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCloudPermissionTemplateName() *string {
	return s.CloudPermissionTemplateName
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetCreatedByPermissionTemplate() *bool {
	return s.CreatedByPermissionTemplate
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) GetStatus() *string {
	return s.Status
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudAccountDescription(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudAccountDescription = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudAccountId(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudAccountId = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudAccountName(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudAccountName = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudAccountRoleDescription(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudAccountRoleDescription = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudAccountRoleExternalId(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudAccountRoleExternalId = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudAccountRoleId(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudAccountRoleId = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudAccountRoleName(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudAccountRoleName = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudAccountVendorType(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudAccountVendorType = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudPermissionTemplateDescription(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudPermissionTemplateDescription = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudPermissionTemplateId(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudPermissionTemplateId = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCloudPermissionTemplateName(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CloudPermissionTemplateName = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetCreatedByPermissionTemplate(v bool) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.CreatedByPermissionTemplate = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) SetStatus(v string) *ListAssumableCloudAccountRolesResponseBodyEntities {
	s.Status = &v
	return s
}

func (s *ListAssumableCloudAccountRolesResponseBodyEntities) Validate() error {
	return dara.Validate(s)
}
