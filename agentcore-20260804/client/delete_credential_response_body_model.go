// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCredentialResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteCredentialResponseBody
	GetCode() *string
	SetData(v *DeleteCredentialResponseBodyData) *DeleteCredentialResponseBody
	GetData() *DeleteCredentialResponseBodyData
	SetHttpStatusCode(v int32) *DeleteCredentialResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteCredentialResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteCredentialResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteCredentialResponseBody
	GetSuccess() *bool
}

type DeleteCredentialResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The information about the deleted credential.
	Data *DeleteCredentialResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message. Returns an error description when the request fails.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// request-123456
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DeleteCredentialResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteCredentialResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteCredentialResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteCredentialResponseBody) GetData() *DeleteCredentialResponseBodyData {
	return s.Data
}

func (s *DeleteCredentialResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteCredentialResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteCredentialResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteCredentialResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteCredentialResponseBody) SetCode(v string) *DeleteCredentialResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteCredentialResponseBody) SetData(v *DeleteCredentialResponseBodyData) *DeleteCredentialResponseBody {
	s.Data = v
	return s
}

func (s *DeleteCredentialResponseBody) SetHttpStatusCode(v int32) *DeleteCredentialResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteCredentialResponseBody) SetMessage(v string) *DeleteCredentialResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteCredentialResponseBody) SetRequestId(v string) *DeleteCredentialResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteCredentialResponseBody) SetSuccess(v bool) *DeleteCredentialResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteCredentialResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteCredentialResponseBodyData struct {
	// The time when the credential was created. The time is in RFC 3339 format and UTC time zone.
	//
	// example:
	//
	// 2026-08-12T03:04:05Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The credential ID.
	//
	// example:
	//
	// cred-123456
	CredentialId *string `json:"credentialId,omitempty" xml:"credentialId,omitempty"`
	// The desensitized credential metadata in JSON string format. The client secret is not returned for OAuth 2.0 credentials.
	//
	// example:
	//
	// {"credentialProviderVendor":"AliyunOAuth2","clientId":"example-client-id"}
	CredentialMetadata *string `json:"credentialMetadata,omitempty" xml:"credentialMetadata,omitempty"`
	// The credential type. apiKey indicates an API key, mcpHeader indicates an MCP request header credential, and oauth2 indicates an OAuth 2.0 credential.
	//
	// example:
	//
	// oauth2
	CredentialType *string `json:"credentialType,omitempty" xml:"credentialType,omitempty"`
	// The purpose description provided when the credential is created or updated.
	//
	// example:
	//
	// Used to access the order query service
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The credential name. It must be unique within the workspace, contain only letters, digits, periods, underscores, and hyphens, and be 3 to 99 characters in length. Runtime reserved names cannot be used.
	//
	// example:
	//
	// model-api-key
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The ID of the region to which the credential belongs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The list of resources to which the credential can be applied.
	ResourceRefs []*DeleteCredentialResponseBodyDataResourceRefs `json:"resourceRefs,omitempty" xml:"resourceRefs,omitempty" type:"Repeated"`
	// The application scope of the credential resource.
	//
	// example:
	//
	// ALL
	ResourceScope *string `json:"resourceScope,omitempty" xml:"resourceScope,omitempty"`
	// The time when the credential was last updated. The time is in RFC 3339 format and UTC time zone.
	//
	// example:
	//
	// 2026-08-13T06:30:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// ws-123456
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s DeleteCredentialResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteCredentialResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteCredentialResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *DeleteCredentialResponseBodyData) GetCredentialId() *string {
	return s.CredentialId
}

func (s *DeleteCredentialResponseBodyData) GetCredentialMetadata() *string {
	return s.CredentialMetadata
}

func (s *DeleteCredentialResponseBodyData) GetCredentialType() *string {
	return s.CredentialType
}

func (s *DeleteCredentialResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *DeleteCredentialResponseBodyData) GetName() *string {
	return s.Name
}

func (s *DeleteCredentialResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteCredentialResponseBodyData) GetResourceRefs() []*DeleteCredentialResponseBodyDataResourceRefs {
	return s.ResourceRefs
}

func (s *DeleteCredentialResponseBodyData) GetResourceScope() *string {
	return s.ResourceScope
}

func (s *DeleteCredentialResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *DeleteCredentialResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DeleteCredentialResponseBodyData) SetCreatedAt(v string) *DeleteCredentialResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetCredentialId(v string) *DeleteCredentialResponseBodyData {
	s.CredentialId = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetCredentialMetadata(v string) *DeleteCredentialResponseBodyData {
	s.CredentialMetadata = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetCredentialType(v string) *DeleteCredentialResponseBodyData {
	s.CredentialType = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetDescription(v string) *DeleteCredentialResponseBodyData {
	s.Description = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetName(v string) *DeleteCredentialResponseBodyData {
	s.Name = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetRegionId(v string) *DeleteCredentialResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetResourceRefs(v []*DeleteCredentialResponseBodyDataResourceRefs) *DeleteCredentialResponseBodyData {
	s.ResourceRefs = v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetResourceScope(v string) *DeleteCredentialResponseBodyData {
	s.ResourceScope = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetUpdatedAt(v string) *DeleteCredentialResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) SetWorkspaceId(v string) *DeleteCredentialResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *DeleteCredentialResponseBodyData) Validate() error {
	if s.ResourceRefs != nil {
		for _, item := range s.ResourceRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DeleteCredentialResponseBodyDataResourceRefs struct {
	// The resource ID.
	//
	// example:
	//
	// agent-xxxx
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The resource name.
	//
	// example:
	//
	// my-agent
	ResourceName *string `json:"resourceName,omitempty" xml:"resourceName,omitempty"`
	// The resource type.
	//
	// example:
	//
	// agent
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
}

func (s DeleteCredentialResponseBodyDataResourceRefs) String() string {
	return dara.Prettify(s)
}

func (s DeleteCredentialResponseBodyDataResourceRefs) GoString() string {
	return s.String()
}

func (s *DeleteCredentialResponseBodyDataResourceRefs) GetResourceId() *string {
	return s.ResourceId
}

func (s *DeleteCredentialResponseBodyDataResourceRefs) GetResourceName() *string {
	return s.ResourceName
}

func (s *DeleteCredentialResponseBodyDataResourceRefs) GetResourceType() *string {
	return s.ResourceType
}

func (s *DeleteCredentialResponseBodyDataResourceRefs) SetResourceId(v string) *DeleteCredentialResponseBodyDataResourceRefs {
	s.ResourceId = &v
	return s
}

func (s *DeleteCredentialResponseBodyDataResourceRefs) SetResourceName(v string) *DeleteCredentialResponseBodyDataResourceRefs {
	s.ResourceName = &v
	return s
}

func (s *DeleteCredentialResponseBodyDataResourceRefs) SetResourceType(v string) *DeleteCredentialResponseBodyDataResourceRefs {
	s.ResourceType = &v
	return s
}

func (s *DeleteCredentialResponseBodyDataResourceRefs) Validate() error {
	return dara.Validate(s)
}
