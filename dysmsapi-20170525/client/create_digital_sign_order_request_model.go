// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDigitalSignOrderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExtendMessage(v string) *CreateDigitalSignOrderRequest
	GetExtendMessage() *string
	SetOrderContext(v map[string]interface{}) *CreateDigitalSignOrderRequest
	GetOrderContext() map[string]interface{}
	SetOrderType(v string) *CreateDigitalSignOrderRequest
	GetOrderType() *string
	SetOwnerId(v int64) *CreateDigitalSignOrderRequest
	GetOwnerId() *int64
	SetQualificationId(v int64) *CreateDigitalSignOrderRequest
	GetQualificationId() *int64
	SetQualificationVersion(v int64) *CreateDigitalSignOrderRequest
	GetQualificationVersion() *int64
	SetResourceOwnerAccount(v string) *CreateDigitalSignOrderRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateDigitalSignOrderRequest
	GetResourceOwnerId() *int64
	SetSignId(v int64) *CreateDigitalSignOrderRequest
	GetSignId() *int64
	SetSignIndustry(v int64) *CreateDigitalSignOrderRequest
	GetSignIndustry() *int64
	SetSignName(v string) *CreateDigitalSignOrderRequest
	GetSignName() *string
	SetSignSource(v int64) *CreateDigitalSignOrderRequest
	GetSignSource() *int64
	SetSubmitter(v string) *CreateDigitalSignOrderRequest
	GetSubmitter() *string
}

type CreateDigitalSignOrderRequest struct {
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
	OrderContext map[string]interface{} `json:"OrderContext,omitempty" xml:"OrderContext,omitempty"`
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

func (s CreateDigitalSignOrderRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalSignOrderRequest) GoString() string {
	return s.String()
}

func (s *CreateDigitalSignOrderRequest) GetExtendMessage() *string {
	return s.ExtendMessage
}

func (s *CreateDigitalSignOrderRequest) GetOrderContext() map[string]interface{} {
	return s.OrderContext
}

func (s *CreateDigitalSignOrderRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *CreateDigitalSignOrderRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateDigitalSignOrderRequest) GetQualificationId() *int64 {
	return s.QualificationId
}

func (s *CreateDigitalSignOrderRequest) GetQualificationVersion() *int64 {
	return s.QualificationVersion
}

func (s *CreateDigitalSignOrderRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateDigitalSignOrderRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateDigitalSignOrderRequest) GetSignId() *int64 {
	return s.SignId
}

func (s *CreateDigitalSignOrderRequest) GetSignIndustry() *int64 {
	return s.SignIndustry
}

func (s *CreateDigitalSignOrderRequest) GetSignName() *string {
	return s.SignName
}

func (s *CreateDigitalSignOrderRequest) GetSignSource() *int64 {
	return s.SignSource
}

func (s *CreateDigitalSignOrderRequest) GetSubmitter() *string {
	return s.Submitter
}

func (s *CreateDigitalSignOrderRequest) SetExtendMessage(v string) *CreateDigitalSignOrderRequest {
	s.ExtendMessage = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetOrderContext(v map[string]interface{}) *CreateDigitalSignOrderRequest {
	s.OrderContext = v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetOrderType(v string) *CreateDigitalSignOrderRequest {
	s.OrderType = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetOwnerId(v int64) *CreateDigitalSignOrderRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetQualificationId(v int64) *CreateDigitalSignOrderRequest {
	s.QualificationId = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetQualificationVersion(v int64) *CreateDigitalSignOrderRequest {
	s.QualificationVersion = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetResourceOwnerAccount(v string) *CreateDigitalSignOrderRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetResourceOwnerId(v int64) *CreateDigitalSignOrderRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetSignId(v int64) *CreateDigitalSignOrderRequest {
	s.SignId = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetSignIndustry(v int64) *CreateDigitalSignOrderRequest {
	s.SignIndustry = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetSignName(v string) *CreateDigitalSignOrderRequest {
	s.SignName = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetSignSource(v int64) *CreateDigitalSignOrderRequest {
	s.SignSource = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) SetSubmitter(v string) *CreateDigitalSignOrderRequest {
	s.Submitter = &v
	return s
}

func (s *CreateDigitalSignOrderRequest) Validate() error {
	return dara.Validate(s)
}
