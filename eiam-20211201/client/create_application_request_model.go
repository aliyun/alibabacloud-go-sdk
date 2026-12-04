// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateApplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationIdentityType(v string) *CreateApplicationRequest
	GetApplicationIdentityType() *string
	SetApplicationName(v string) *CreateApplicationRequest
	GetApplicationName() *string
	SetApplicationOwner(v *CreateApplicationRequestApplicationOwner) *CreateApplicationRequest
	GetApplicationOwner() *CreateApplicationRequestApplicationOwner
	SetApplicationSceneType(v string) *CreateApplicationRequest
	GetApplicationSceneType() *string
	SetApplicationSourceType(v string) *CreateApplicationRequest
	GetApplicationSourceType() *string
	SetApplicationTemplateId(v string) *CreateApplicationRequest
	GetApplicationTemplateId() *string
	SetCustomFields(v []*CreateApplicationRequestCustomFields) *CreateApplicationRequest
	GetCustomFields() []*CreateApplicationRequestCustomFields
	SetDescription(v string) *CreateApplicationRequest
	GetDescription() *string
	SetInstanceId(v string) *CreateApplicationRequest
	GetInstanceId() *string
	SetLogoUrl(v string) *CreateApplicationRequest
	GetLogoUrl() *string
	SetSsoType(v string) *CreateApplicationRequest
	GetSsoType() *string
}

type CreateApplicationRequest struct {
	// The application identity type. Default value: application. Valid values:
	//
	// - application: application
	//
	// - agent: agent
	//
	// example:
	//
	// application
	ApplicationIdentityType *string `json:"ApplicationIdentityType,omitempty" xml:"ApplicationIdentityType,omitempty"`
	// The application name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Ram Account SSO
	ApplicationName *string `json:"ApplicationName,omitempty" xml:"ApplicationName,omitempty"`
	// The owner of the application.
	ApplicationOwner *CreateApplicationRequestApplicationOwner `json:"ApplicationOwner,omitempty" xml:"ApplicationOwner,omitempty" type:"Struct"`
	// Common scenarios. Valid values: standard and model_service. Default value: standard. Unknown values are processed as standard. The model_service value requires the application identity to be application, the protocol to be oauth2 or m2m, and M2M to be enabled.
	//
	// example:
	//
	// standard
	ApplicationSceneType *string `json:"ApplicationSceneType,omitempty" xml:"ApplicationSceneType,omitempty"`
	// The source from which the application is created. Valid values:
	//
	// - urn:alibaba:idaas:app:source:template: application template
	//
	// - urn:alibaba:idaas:app:source:standard: standard protocol
	//
	// This parameter is required.
	//
	// example:
	//
	// urn:alibaba:idaas:app:source:standard
	ApplicationSourceType *string `json:"ApplicationSourceType,omitempty" xml:"ApplicationSourceType,omitempty"`
	// The ID of the application template. This parameter is required when the ApplicationSourceType parameter is set to urn:alibaba:idaas:app:source:template.
	//
	// example:
	//
	// apt_ramuser_mjqrsi
	ApplicationTemplateId *string `json:"ApplicationTemplateId,omitempty" xml:"ApplicationTemplateId,omitempty"`
	// The list of extended fields for the application.
	CustomFields []*CreateApplicationRequestCustomFields `json:"CustomFields,omitempty" xml:"CustomFields,omitempty" type:"Repeated"`
	// The application description.
	//
	// example:
	//
	// RAM account SSO application
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// idaas_ue2jvisn35ea5lmthk2676xxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The URL of the application logo.
	//
	// example:
	//
	// https://oss.cn-hangzhou.aliyuncs.com/logo.png
	LogoUrl *string `json:"LogoUrl,omitempty" xml:"LogoUrl,omitempty"`
	// The single sign-on protocol. Valid values:
	//
	// - saml2: SAML 2.0 protocol
	//
	// - oidc: OpenID Connect protocol
	//
	// This parameter is required.
	//
	// example:
	//
	// saml2
	SsoType *string `json:"SsoType,omitempty" xml:"SsoType,omitempty"`
}

func (s CreateApplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateApplicationRequest) GoString() string {
	return s.String()
}

func (s *CreateApplicationRequest) GetApplicationIdentityType() *string {
	return s.ApplicationIdentityType
}

func (s *CreateApplicationRequest) GetApplicationName() *string {
	return s.ApplicationName
}

func (s *CreateApplicationRequest) GetApplicationOwner() *CreateApplicationRequestApplicationOwner {
	return s.ApplicationOwner
}

func (s *CreateApplicationRequest) GetApplicationSceneType() *string {
	return s.ApplicationSceneType
}

func (s *CreateApplicationRequest) GetApplicationSourceType() *string {
	return s.ApplicationSourceType
}

func (s *CreateApplicationRequest) GetApplicationTemplateId() *string {
	return s.ApplicationTemplateId
}

func (s *CreateApplicationRequest) GetCustomFields() []*CreateApplicationRequestCustomFields {
	return s.CustomFields
}

func (s *CreateApplicationRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateApplicationRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateApplicationRequest) GetLogoUrl() *string {
	return s.LogoUrl
}

func (s *CreateApplicationRequest) GetSsoType() *string {
	return s.SsoType
}

func (s *CreateApplicationRequest) SetApplicationIdentityType(v string) *CreateApplicationRequest {
	s.ApplicationIdentityType = &v
	return s
}

func (s *CreateApplicationRequest) SetApplicationName(v string) *CreateApplicationRequest {
	s.ApplicationName = &v
	return s
}

func (s *CreateApplicationRequest) SetApplicationOwner(v *CreateApplicationRequestApplicationOwner) *CreateApplicationRequest {
	s.ApplicationOwner = v
	return s
}

func (s *CreateApplicationRequest) SetApplicationSceneType(v string) *CreateApplicationRequest {
	s.ApplicationSceneType = &v
	return s
}

func (s *CreateApplicationRequest) SetApplicationSourceType(v string) *CreateApplicationRequest {
	s.ApplicationSourceType = &v
	return s
}

func (s *CreateApplicationRequest) SetApplicationTemplateId(v string) *CreateApplicationRequest {
	s.ApplicationTemplateId = &v
	return s
}

func (s *CreateApplicationRequest) SetCustomFields(v []*CreateApplicationRequestCustomFields) *CreateApplicationRequest {
	s.CustomFields = v
	return s
}

func (s *CreateApplicationRequest) SetDescription(v string) *CreateApplicationRequest {
	s.Description = &v
	return s
}

func (s *CreateApplicationRequest) SetInstanceId(v string) *CreateApplicationRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateApplicationRequest) SetLogoUrl(v string) *CreateApplicationRequest {
	s.LogoUrl = &v
	return s
}

func (s *CreateApplicationRequest) SetSsoType(v string) *CreateApplicationRequest {
	s.SsoType = &v
	return s
}

func (s *CreateApplicationRequest) Validate() error {
	if s.ApplicationOwner != nil {
		if err := s.ApplicationOwner.Validate(); err != nil {
			return err
		}
	}
	if s.CustomFields != nil {
		for _, item := range s.CustomFields {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateApplicationRequestApplicationOwner struct {
	// The list of user group IDs.
	GroupIds []*string `json:"GroupIds,omitempty" xml:"GroupIds,omitempty" type:"Repeated"`
	// The list of user IDs.
	UserIds []*string `json:"UserIds,omitempty" xml:"UserIds,omitempty" type:"Repeated"`
}

func (s CreateApplicationRequestApplicationOwner) String() string {
	return dara.Prettify(s)
}

func (s CreateApplicationRequestApplicationOwner) GoString() string {
	return s.String()
}

func (s *CreateApplicationRequestApplicationOwner) GetGroupIds() []*string {
	return s.GroupIds
}

func (s *CreateApplicationRequestApplicationOwner) GetUserIds() []*string {
	return s.UserIds
}

func (s *CreateApplicationRequestApplicationOwner) SetGroupIds(v []*string) *CreateApplicationRequestApplicationOwner {
	s.GroupIds = v
	return s
}

func (s *CreateApplicationRequestApplicationOwner) SetUserIds(v []*string) *CreateApplicationRequestApplicationOwner {
	s.UserIds = v
	return s
}

func (s *CreateApplicationRequestApplicationOwner) Validate() error {
	return dara.Validate(s)
}

type CreateApplicationRequestCustomFields struct {
	// The identifier of the extended field.
	//
	// example:
	//
	// agent_type
	FieldName *string `json:"FieldName,omitempty" xml:"FieldName,omitempty"`
	// The value of the application extension field. If FieldName is set to agentType, valid values are bailian, pai, dify, and volcano. If FieldName is set to agentExternalId, enter the corresponding value.
	//
	// example:
	//
	// bailian
	FieldValue *string `json:"FieldValue,omitempty" xml:"FieldValue,omitempty"`
}

func (s CreateApplicationRequestCustomFields) String() string {
	return dara.Prettify(s)
}

func (s CreateApplicationRequestCustomFields) GoString() string {
	return s.String()
}

func (s *CreateApplicationRequestCustomFields) GetFieldName() *string {
	return s.FieldName
}

func (s *CreateApplicationRequestCustomFields) GetFieldValue() *string {
	return s.FieldValue
}

func (s *CreateApplicationRequestCustomFields) SetFieldName(v string) *CreateApplicationRequestCustomFields {
	s.FieldName = &v
	return s
}

func (s *CreateApplicationRequestCustomFields) SetFieldValue(v string) *CreateApplicationRequestCustomFields {
	s.FieldValue = &v
	return s
}

func (s *CreateApplicationRequestCustomFields) Validate() error {
	return dara.Validate(s)
}
