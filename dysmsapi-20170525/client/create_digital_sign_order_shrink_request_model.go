// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDigitalSignOrderShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExtendMessage(v string) *CreateDigitalSignOrderShrinkRequest
	GetExtendMessage() *string
	SetOrderContextShrink(v string) *CreateDigitalSignOrderShrinkRequest
	GetOrderContextShrink() *string
	SetOrderType(v string) *CreateDigitalSignOrderShrinkRequest
	GetOrderType() *string
	SetOwnerId(v int64) *CreateDigitalSignOrderShrinkRequest
	GetOwnerId() *int64
	SetQualificationId(v int64) *CreateDigitalSignOrderShrinkRequest
	GetQualificationId() *int64
	SetQualificationVersion(v int64) *CreateDigitalSignOrderShrinkRequest
	GetQualificationVersion() *int64
	SetResourceOwnerAccount(v string) *CreateDigitalSignOrderShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateDigitalSignOrderShrinkRequest
	GetResourceOwnerId() *int64
	SetSignId(v int64) *CreateDigitalSignOrderShrinkRequest
	GetSignId() *int64
	SetSignIndustry(v int64) *CreateDigitalSignOrderShrinkRequest
	GetSignIndustry() *int64
	SetSignName(v string) *CreateDigitalSignOrderShrinkRequest
	GetSignName() *string
	SetSignSource(v int64) *CreateDigitalSignOrderShrinkRequest
	GetSignSource() *int64
	SetSubmitter(v string) *CreateDigitalSignOrderShrinkRequest
	GetSubmitter() *string
}

type CreateDigitalSignOrderShrinkRequest struct {
	// Optional.
	//
	// example:
	//
	// example
	ExtendMessage *string `json:"ExtendMessage,omitempty" xml:"ExtendMessage,omitempty"`
	// The qualification information. This parameter is required when you create a signature. It is also required when you update a signature and change the qualification information.
	//
	// - qualificationCompanyName: the enterprise name. Only the middle dot (·), Chinese brackets (【】 and （）), English parentheses (()), and spaces are supported. Other symbols or number-only names are not allowed. The length cannot exceed 150 characters.
	//
	// - qualificationOrganizationCode: the unified social credit code of the enterprise. Only an 18-character unified social credit code consisting of digits and uppercase or lowercase English letters is supported.
	//
	// - qualificationAdminName: the name of the handler (in Chinese) or the legal representative.
	//
	// - qualificationAdminIDCard: the ID card number of the handler. Only 18-character ID card numbers consisting of digits and letters are supported.
	//
	// - qualificationLegalPersonName: the name of the legal representative or the handler.
	//
	// - qualificationLegalPersonIDCard: the ID card number of the legal representative. Only 18-character ID card numbers consisting of digits and letters are supported.
	//
	// example:
	//
	// {
	//
	//   "qualificationCompanyName": "Ali Aba",
	//
	//   "qualificationOrganizationCode": "91330106MA2A0XABCD",
	//
	//   "qualificationLegalPersonName": "Zhang San",
	//
	//   "qualificationLegalPersonIDCard": "110105199001011234",
	//
	//   "qualificationAdminName": "Li Si",
	//
	//   "qualificationAdminIDCard": "11010519900101****"
	//
	// }
	OrderContextShrink *string `json:"OrderContext,omitempty" xml:"OrderContext,omitempty"`
	// Required. The request type. Specifies the signature management operation to perform based on the enumerated values: create, update, or delete.
	//
	// - UPDATE_DIGITALSMS_SIGN (Update)
	//
	// - DELETE_DIGITALSMS_SIGN (Delete)
	//
	// - CREATE_DIGITALSMS_SIGN (Create)
	//
	// example:
	//
	// CREATE_DIGITALSMS_SIGN
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	OwnerId   *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// Optional.
	//
	// example:
	//
	// 41
	QualificationId *int64 `json:"QualificationId,omitempty" xml:"QualificationId,omitempty"`
	// Optional.
	//
	// example:
	//
	// 49
	QualificationVersion *int64  `json:"QualificationVersion,omitempty" xml:"QualificationVersion,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The signature ID. The unique identifier of the signature in the system.
	//
	// example:
	//
	// 80
	SignId *int64 `json:"SignId,omitempty" xml:"SignId,omitempty"`
	// The industry type. Valid values:
	//
	// - 0: General.
	//
	// - 1: E-commerce retail.
	//
	// This parameter is required when you create or update a signature. It is optional when you delete a signature.
	//
	// example:
	//
	// 0
	SignIndustry *int64 `json:"SignIndustry,omitempty" xml:"SignIndustry,omitempty"`
	// The signature name. This parameter is required when you create, update, or delete a signature.
	//
	// 1. The signature name can contain only Chinese characters, a combination of Chinese and English characters, a combination of Chinese characters and numbers, or a combination of English characters and numbers. The length must be 2 to 16 characters.
	//
	// 2. Input limits:
	//
	// - Special characters are not allowed, including but not limited to $, &, %, #, @, !, ^, *, (, ), _, +, -, =, {, }, [, ], |, ;, :, \", ", <, >, ,, ., /, ?, ~, and `.
	//
	// - Names containing only English letters are not supported.
	//
	// - Names containing only numbers are not supported. Spaces are strictly prohibited, including single or multiple consecutive spaces.
	//
	// - Emojis are not allowed.
	//
	// example:
	//
	// 阿里云商城
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The signature source. Valid values:
	//
	// - 0: Enterprise or institution.
	//
	// - 2: App.
	//
	// - 4: E-commerce or flagship store.
	//
	// - 5: Trademark name.
	//
	// This parameter is required when you create or update a signature. It is optional when you delete a signature.
	//
	// example:
	//
	// 0
	SignSource *int64 `json:"SignSource,omitempty" xml:"SignSource,omitempty"`
	// Optional.
	//
	// example:
	//
	// 110000001750080
	Submitter *string `json:"Submitter,omitempty" xml:"Submitter,omitempty"`
}

func (s CreateDigitalSignOrderShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalSignOrderShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateDigitalSignOrderShrinkRequest) GetExtendMessage() *string {
	return s.ExtendMessage
}

func (s *CreateDigitalSignOrderShrinkRequest) GetOrderContextShrink() *string {
	return s.OrderContextShrink
}

func (s *CreateDigitalSignOrderShrinkRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *CreateDigitalSignOrderShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateDigitalSignOrderShrinkRequest) GetQualificationId() *int64 {
	return s.QualificationId
}

func (s *CreateDigitalSignOrderShrinkRequest) GetQualificationVersion() *int64 {
	return s.QualificationVersion
}

func (s *CreateDigitalSignOrderShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateDigitalSignOrderShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateDigitalSignOrderShrinkRequest) GetSignId() *int64 {
	return s.SignId
}

func (s *CreateDigitalSignOrderShrinkRequest) GetSignIndustry() *int64 {
	return s.SignIndustry
}

func (s *CreateDigitalSignOrderShrinkRequest) GetSignName() *string {
	return s.SignName
}

func (s *CreateDigitalSignOrderShrinkRequest) GetSignSource() *int64 {
	return s.SignSource
}

func (s *CreateDigitalSignOrderShrinkRequest) GetSubmitter() *string {
	return s.Submitter
}

func (s *CreateDigitalSignOrderShrinkRequest) SetExtendMessage(v string) *CreateDigitalSignOrderShrinkRequest {
	s.ExtendMessage = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetOrderContextShrink(v string) *CreateDigitalSignOrderShrinkRequest {
	s.OrderContextShrink = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetOrderType(v string) *CreateDigitalSignOrderShrinkRequest {
	s.OrderType = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetOwnerId(v int64) *CreateDigitalSignOrderShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetQualificationId(v int64) *CreateDigitalSignOrderShrinkRequest {
	s.QualificationId = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetQualificationVersion(v int64) *CreateDigitalSignOrderShrinkRequest {
	s.QualificationVersion = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetResourceOwnerAccount(v string) *CreateDigitalSignOrderShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetResourceOwnerId(v int64) *CreateDigitalSignOrderShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetSignId(v int64) *CreateDigitalSignOrderShrinkRequest {
	s.SignId = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetSignIndustry(v int64) *CreateDigitalSignOrderShrinkRequest {
	s.SignIndustry = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetSignName(v string) *CreateDigitalSignOrderShrinkRequest {
	s.SignName = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetSignSource(v int64) *CreateDigitalSignOrderShrinkRequest {
	s.SignSource = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) SetSubmitter(v string) *CreateDigitalSignOrderShrinkRequest {
	s.Submitter = &v
	return s
}

func (s *CreateDigitalSignOrderShrinkRequest) Validate() error {
	return dara.Validate(s)
}
