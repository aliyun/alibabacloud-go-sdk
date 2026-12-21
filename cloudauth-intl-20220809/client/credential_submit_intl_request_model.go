// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCredentialSubmitIntlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckRuleConfig(v string) *CredentialSubmitIntlRequest
	GetCheckRuleConfig() *string
	SetCredentialOcrPictureBase64(v string) *CredentialSubmitIntlRequest
	GetCredentialOcrPictureBase64() *string
	SetCredentialOcrPictureUrl(v string) *CredentialSubmitIntlRequest
	GetCredentialOcrPictureUrl() *string
	SetDocType(v string) *CredentialSubmitIntlRequest
	GetDocType() *string
	SetFileInputType(v string) *CredentialSubmitIntlRequest
	GetFileInputType() *string
	SetFraudCheck(v string) *CredentialSubmitIntlRequest
	GetFraudCheck() *string
	SetIdQuality(v string) *CredentialSubmitIntlRequest
	GetIdQuality() *string
	SetMerchantBizId(v string) *CredentialSubmitIntlRequest
	GetMerchantBizId() *string
	SetOcrArea(v string) *CredentialSubmitIntlRequest
	GetOcrArea() *string
	SetOcrTranslation(v string) *CredentialSubmitIntlRequest
	GetOcrTranslation() *string
	SetOcrValueStandard(v string) *CredentialSubmitIntlRequest
	GetOcrValueStandard() *string
	SetProductCode(v string) *CredentialSubmitIntlRequest
	GetProductCode() *string
	SetSceneCode(v string) *CredentialSubmitIntlRequest
	GetSceneCode() *string
}

type CredentialSubmitIntlRequest struct {
	// The field validation rule configuration, which is a JSON string.
	//
	// example:
	//
	// {
	//
	// 	"address_rule": "Includes Address Hangzhou***",
	//
	// 	"name_rule": "Includes Name Zhang*",
	//
	// 	"date_of_issue_rule": "Within 2026.05.20"
	//
	// }
	CheckRuleConfig *string `json:"CheckRuleConfig,omitempty" xml:"CheckRuleConfig,omitempty"`
	// The Base64-encoded image. If you choose to pass the photo in this way, check the photo size and do not pass an excessively large photo.
	//
	// example:
	//
	// base64
	CredentialOcrPictureBase64 *string `json:"CredentialOcrPictureBase64,omitempty" xml:"CredentialOcrPictureBase64,omitempty"`
	// The image URL, which must be an HTTP or HTTPS link accessible over the Internet.
	//
	// example:
	//
	// https://***
	CredentialOcrPictureUrl *string `json:"CredentialOcrPictureUrl,omitempty" xml:"CredentialOcrPictureUrl,omitempty"`
	// The credential type. Valid values:
	//
	// - 02: Vehicle registration certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// 02
	DocType *string `json:"DocType,omitempty" xml:"DocType,omitempty"`
	// The material input type. Valid values:
	//
	// - IMAGE: Image. This is the default value.
	//
	// - PDF: PDF format.
	//
	// example:
	//
	// IMAGE
	FileInputType *string `json:"FileInputType,omitempty" xml:"FileInputType,omitempty"`
	// Specifies whether to enable tampering detection. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	FraudCheck *string `json:"FraudCheck,omitempty" xml:"FraudCheck,omitempty"`
	// Specifies whether to enable quality check. Valid values:
	//
	// - Y: Enabled.
	//
	// - N: Disabled.
	//
	// example:
	//
	// Y
	IdQuality *string `json:"IdQuality,omitempty" xml:"IdQuality,omitempty"`
	// The custom unique business identifier on the merchant side, which is used for subsequent troubleshooting. The value can be up to 32 characters in length and can contain letters and digits. Make sure that the value is unique.
	//
	// This parameter is required.
	//
	// example:
	//
	// e0c34a***353888
	MerchantBizId *string `json:"MerchantBizId,omitempty" xml:"MerchantBizId,omitempty"`
	// The extraction type. Valid values:
	//
	// - 0201: Thailand vehicle registration certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0201
	OcrArea *string `json:"OcrArea,omitempty" xml:"OcrArea,omitempty"`
	// Specifies whether to enable translation. Valid values:
	//
	// - 0: Disabled.
	//
	// - 1: Enabled.
	//
	// example:
	//
	// 1
	OcrTranslation *string `json:"OcrTranslation,omitempty" xml:"OcrTranslation,omitempty"`
	// Specifies whether to enable OCR result standardization. Valid values:
	//
	// - 0: Disabled.
	//
	// - 1: Enabled.
	//
	// example:
	//
	// 1
	OcrValueStandard *string `json:"OcrValueStandard,omitempty" xml:"OcrValueStandard,omitempty"`
	// The product solution to be integrated. Valid value: CREDENTIAL_RECOGNITION.
	//
	// This parameter is required.
	//
	// example:
	//
	// CREDENTIAL_RECOGNITION
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The custom authentication scene ID, which is used to query related records by entering this scene ID in the console. The value can be up to 10 characters in length and can contain letters, digits, and underscores.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123****123
	SceneCode *string `json:"SceneCode,omitempty" xml:"SceneCode,omitempty"`
}

func (s CredentialSubmitIntlRequest) String() string {
	return dara.Prettify(s)
}

func (s CredentialSubmitIntlRequest) GoString() string {
	return s.String()
}

func (s *CredentialSubmitIntlRequest) GetCheckRuleConfig() *string {
	return s.CheckRuleConfig
}

func (s *CredentialSubmitIntlRequest) GetCredentialOcrPictureBase64() *string {
	return s.CredentialOcrPictureBase64
}

func (s *CredentialSubmitIntlRequest) GetCredentialOcrPictureUrl() *string {
	return s.CredentialOcrPictureUrl
}

func (s *CredentialSubmitIntlRequest) GetDocType() *string {
	return s.DocType
}

func (s *CredentialSubmitIntlRequest) GetFileInputType() *string {
	return s.FileInputType
}

func (s *CredentialSubmitIntlRequest) GetFraudCheck() *string {
	return s.FraudCheck
}

func (s *CredentialSubmitIntlRequest) GetIdQuality() *string {
	return s.IdQuality
}

func (s *CredentialSubmitIntlRequest) GetMerchantBizId() *string {
	return s.MerchantBizId
}

func (s *CredentialSubmitIntlRequest) GetOcrArea() *string {
	return s.OcrArea
}

func (s *CredentialSubmitIntlRequest) GetOcrTranslation() *string {
	return s.OcrTranslation
}

func (s *CredentialSubmitIntlRequest) GetOcrValueStandard() *string {
	return s.OcrValueStandard
}

func (s *CredentialSubmitIntlRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *CredentialSubmitIntlRequest) GetSceneCode() *string {
	return s.SceneCode
}

func (s *CredentialSubmitIntlRequest) SetCheckRuleConfig(v string) *CredentialSubmitIntlRequest {
	s.CheckRuleConfig = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetCredentialOcrPictureBase64(v string) *CredentialSubmitIntlRequest {
	s.CredentialOcrPictureBase64 = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetCredentialOcrPictureUrl(v string) *CredentialSubmitIntlRequest {
	s.CredentialOcrPictureUrl = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetDocType(v string) *CredentialSubmitIntlRequest {
	s.DocType = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetFileInputType(v string) *CredentialSubmitIntlRequest {
	s.FileInputType = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetFraudCheck(v string) *CredentialSubmitIntlRequest {
	s.FraudCheck = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetIdQuality(v string) *CredentialSubmitIntlRequest {
	s.IdQuality = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetMerchantBizId(v string) *CredentialSubmitIntlRequest {
	s.MerchantBizId = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetOcrArea(v string) *CredentialSubmitIntlRequest {
	s.OcrArea = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetOcrTranslation(v string) *CredentialSubmitIntlRequest {
	s.OcrTranslation = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetOcrValueStandard(v string) *CredentialSubmitIntlRequest {
	s.OcrValueStandard = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetProductCode(v string) *CredentialSubmitIntlRequest {
	s.ProductCode = &v
	return s
}

func (s *CredentialSubmitIntlRequest) SetSceneCode(v string) *CredentialSubmitIntlRequest {
	s.SceneCode = &v
	return s
}

func (s *CredentialSubmitIntlRequest) Validate() error {
	return dara.Validate(s)
}
