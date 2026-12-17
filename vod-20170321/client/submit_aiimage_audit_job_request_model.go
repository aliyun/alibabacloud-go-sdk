// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAIImageAuditJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCensorProvider(v string) *SubmitAIImageAuditJobRequest
	GetCensorProvider() *string
	SetImageService(v string) *SubmitAIImageAuditJobRequest
	GetImageService() *string
	SetMediaAuditConfiguration(v string) *SubmitAIImageAuditJobRequest
	GetMediaAuditConfiguration() *string
	SetMediaId(v string) *SubmitAIImageAuditJobRequest
	GetMediaId() *string
	SetOwnerAccount(v string) *SubmitAIImageAuditJobRequest
	GetOwnerAccount() *string
	SetOwnerId(v string) *SubmitAIImageAuditJobRequest
	GetOwnerId() *string
	SetResourceOwnerAccount(v string) *SubmitAIImageAuditJobRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v string) *SubmitAIImageAuditJobRequest
	GetResourceOwnerId() *string
	SetServiceParameters(v string) *SubmitAIImageAuditJobRequest
	GetServiceParameters() *string
	SetTemplateId(v string) *SubmitAIImageAuditJobRequest
	GetTemplateId() *string
}

type SubmitAIImageAuditJobRequest struct {
	// The image review engine. If this parameter is not specified, MTS review is used. If you set this parameter to `GreenEnhanced`, Content Moderation Enhanced Edition is used.
	//
	// example:
	//
	// GreenEnhanced
	CensorProvider *string `json:"CensorProvider,omitempty" xml:"CensorProvider,omitempty"`
	// The image review service name when you use Content Moderation Enhanced Edition for review. If this parameter is not specified, `baselineCheck` (general baseline check) is used.
	//
	// example:
	//
	// baselineCheck
	ImageService *string `json:"ImageService,omitempty" xml:"ImageService,omitempty"`
	// The configuration information of the review task.
	//
	// - Other configuration items for the review task. Currently, only the ResourceType field is supported. This field specifies the media file type, and the review standards and rules can be adjusted based on the type.
	//
	// - ResourceType usage instructions: Only letters, digits, and underscores are allowed.
	//
	// >- You can customize the ResourceType field based on the usage instructions. After customization, [fill out the Yida form](https://yida.alibaba-inc.com/o/ticketapply) and commit it to Alibaba Cloud for spooling before the changes take effect.
	//
	// >- To adjust the review standards and rules for a specific ResourceType, [fill out the Yida form](https://yida.alibaba-inc.com/o/ticketapply) to request technical support.
	//
	// example:
	//
	// {"ResourceType":"****_short_video"}
	MediaAuditConfiguration *string `json:"MediaAuditConfiguration,omitempty" xml:"MediaAuditConfiguration,omitempty"`
	// The image ID.
	//
	// The unique identifier of the image returned after the image is uploaded to ApsaraVideo VOD.
	//
	// Before uploading the image, call the [CreateUploadImage](~~CreateUploadImage~~) operation to obtain the upload URL and credential, and then upload the file. The CreateUploadImage operation only retrieves the upload URL and credential and does not upload the file.
	//
	// This parameter is required.
	//
	// example:
	//
	// f1aa3024aee64*****6dc8ca20dbc320
	MediaId              *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *string `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *string `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The image review parameters passed to Content Moderation Enhanced Edition, in JSON string format. You can use `dataId` to identify the image to be reviewed. ApsaraVideo VOD automatically populates `imageUrl` and overwrites any passed value with the same name. If JSON parsing fails, the system ignores the custom parameters.
	//
	// example:
	//
	// {"dataId":"image-audit-001"}
	ServiceParameters *string `json:"ServiceParameters,omitempty" xml:"ServiceParameters,omitempty"`
	// The AI template ID. You can obtain the ID by using one of the following methods:
	//
	// - Call the [Add an AI template](https://help.aliyun.com/document_detail/102930.html) operation. The AI template ID is the value of the TemplateId response parameter.
	//
	// - After the AI template is added, call the [Query AI templates](https://help.aliyun.com/document_detail/102936.html) operation to query the AI template ID. The ID is the value of the TemplateId response parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// a07a7f7d7d10eb9fd999e56ecc****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s SubmitAIImageAuditJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAIImageAuditJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitAIImageAuditJobRequest) GetCensorProvider() *string {
	return s.CensorProvider
}

func (s *SubmitAIImageAuditJobRequest) GetImageService() *string {
	return s.ImageService
}

func (s *SubmitAIImageAuditJobRequest) GetMediaAuditConfiguration() *string {
	return s.MediaAuditConfiguration
}

func (s *SubmitAIImageAuditJobRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *SubmitAIImageAuditJobRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *SubmitAIImageAuditJobRequest) GetOwnerId() *string {
	return s.OwnerId
}

func (s *SubmitAIImageAuditJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitAIImageAuditJobRequest) GetResourceOwnerId() *string {
	return s.ResourceOwnerId
}

func (s *SubmitAIImageAuditJobRequest) GetServiceParameters() *string {
	return s.ServiceParameters
}

func (s *SubmitAIImageAuditJobRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SubmitAIImageAuditJobRequest) SetCensorProvider(v string) *SubmitAIImageAuditJobRequest {
	s.CensorProvider = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetImageService(v string) *SubmitAIImageAuditJobRequest {
	s.ImageService = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetMediaAuditConfiguration(v string) *SubmitAIImageAuditJobRequest {
	s.MediaAuditConfiguration = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetMediaId(v string) *SubmitAIImageAuditJobRequest {
	s.MediaId = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetOwnerAccount(v string) *SubmitAIImageAuditJobRequest {
	s.OwnerAccount = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetOwnerId(v string) *SubmitAIImageAuditJobRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetResourceOwnerAccount(v string) *SubmitAIImageAuditJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetResourceOwnerId(v string) *SubmitAIImageAuditJobRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetServiceParameters(v string) *SubmitAIImageAuditJobRequest {
	s.ServiceParameters = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) SetTemplateId(v string) *SubmitAIImageAuditJobRequest {
	s.TemplateId = &v
	return s
}

func (s *SubmitAIImageAuditJobRequest) Validate() error {
	return dara.Validate(s)
}
