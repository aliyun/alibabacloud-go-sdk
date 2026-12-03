// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSmsAuthorizationLetterShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthorization(v string) *CreateSmsAuthorizationLetterShrinkRequest
	GetAuthorization() *string
	SetAuthorizationLetterExpDate(v string) *CreateSmsAuthorizationLetterShrinkRequest
	GetAuthorizationLetterExpDate() *string
	SetAuthorizationLetterName(v string) *CreateSmsAuthorizationLetterShrinkRequest
	GetAuthorizationLetterName() *string
	SetAuthorizationLetterPic(v string) *CreateSmsAuthorizationLetterShrinkRequest
	GetAuthorizationLetterPic() *string
	SetOrganizationCode(v string) *CreateSmsAuthorizationLetterShrinkRequest
	GetOrganizationCode() *string
	SetOwnerId(v int64) *CreateSmsAuthorizationLetterShrinkRequest
	GetOwnerId() *int64
	SetProxyAuthorization(v string) *CreateSmsAuthorizationLetterShrinkRequest
	GetProxyAuthorization() *string
	SetResourceOwnerAccount(v string) *CreateSmsAuthorizationLetterShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateSmsAuthorizationLetterShrinkRequest
	GetResourceOwnerId() *int64
	SetSignListShrink(v string) *CreateSmsAuthorizationLetterShrinkRequest
	GetSignListShrink() *string
}

type CreateSmsAuthorizationLetterShrinkRequest struct {
	// The authorizer, which is the signature owner. Only the middle dot `·`, Chinese brackets `【】（）`, English parentheses `()`, and spaces are supported as symbols. Other symbols or pure numeric input is not allowed. The maximum length is 150 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Cainiao Network Technology Co., Ltd
	Authorization *string `json:"Authorization,omitempty" xml:"Authorization,omitempty"`
	// The validity period of the authorization letter. Format: `YYYY-MM-DD~YYYY-MM-DD`.
	//
	// > The recommended validity period is 1 to 3 years. Set a reasonable time period to avoid an excessively long or short validity period.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-01-01~2026-01-01
	AuthorizationLetterExpDate *string `json:"AuthorizationLetterExpDate,omitempty" xml:"AuthorizationLetterExpDate,omitempty"`
	// The name of the authorization letter. The name cannot be the same as any of your other authorization letters. Only Chinese characters, English letters, or combinations with numbers are supported. Symbols or pure numeric input is not allowed. The maximum length is 100 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Cainiao Company Authorization Letter
	AuthorizationLetterName *string `json:"AuthorizationLetterName,omitempty" xml:"AuthorizationLetterName,omitempty"`
	// The fileKey of the authorization letter.
	//
	// 1. The file information of the authorization letter uploaded to OSS. Download the [authorization letter template](https://help-static-aliyun-doc.aliyuncs.com/file-manage-files/zh-CN/20250414/bvpcmo/%E6%8E%88%E6%9D%83%E5%A7%94%E6%89%98%E4%B9%A6%E6%A8%A1%E7%89%88.doc), fill in the template according to the [specifications](https://help.aliyun.com/document_detail/56741.html), stamp it, and upload it. File upload requirements:
	//
	// - The file name cannot contain Chinese characters or special characters.
	//
	// - Only images in jpg, png, gif, or jpeg format are supported. The image size cannot exceed 5 MB.
	//
	// 2. For information about how to obtain the fileKey, see [Upload a file through OSS](https://help.aliyun.com/document_detail/2833114.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456/test1719383196031.jpg
	AuthorizationLetterPic *string `json:"AuthorizationLetterPic,omitempty" xml:"AuthorizationLetterPic,omitempty"`
	// The unified social credit code of the authorizer. The maximum length is 150 characters. The credit code must be consistent with the unified social credit code field in the qualification information bound to the signature. Otherwise, the signature creation fails.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9****************A
	OrganizationCode *string `json:"OrganizationCode,omitempty" xml:"OrganizationCode,omitempty"`
	OwnerId          *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The authorized party, which is the signature applicant. Only the middle dot `·`, Chinese brackets `【】（）`, English parentheses `()`, and spaces are supported as symbols. Other symbols or pure numeric input is not allowed. The maximum length is 150 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alipay (China) Network Technology Co., Ltd
	ProxyAuthorization   *string `json:"ProxyAuthorization,omitempty" xml:"ProxyAuthorization,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The list of authorized signatures. The number of signatures cannot exceed 100.
	//
	// > We recommend that you authorize all signatures that you may need in the authorization letter at one time. This prevents signature applications from being rejected because the signature is not within the scope of the authorization letter, which would require you to create a new authorization letter.
	//
	// This parameter is required.
	SignListShrink *string `json:"SignList,omitempty" xml:"SignList,omitempty"`
}

func (s CreateSmsAuthorizationLetterShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSmsAuthorizationLetterShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetAuthorization() *string {
	return s.Authorization
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetAuthorizationLetterExpDate() *string {
	return s.AuthorizationLetterExpDate
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetAuthorizationLetterName() *string {
	return s.AuthorizationLetterName
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetAuthorizationLetterPic() *string {
	return s.AuthorizationLetterPic
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetOrganizationCode() *string {
	return s.OrganizationCode
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetProxyAuthorization() *string {
	return s.ProxyAuthorization
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) GetSignListShrink() *string {
	return s.SignListShrink
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetAuthorization(v string) *CreateSmsAuthorizationLetterShrinkRequest {
	s.Authorization = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetAuthorizationLetterExpDate(v string) *CreateSmsAuthorizationLetterShrinkRequest {
	s.AuthorizationLetterExpDate = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetAuthorizationLetterName(v string) *CreateSmsAuthorizationLetterShrinkRequest {
	s.AuthorizationLetterName = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetAuthorizationLetterPic(v string) *CreateSmsAuthorizationLetterShrinkRequest {
	s.AuthorizationLetterPic = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetOrganizationCode(v string) *CreateSmsAuthorizationLetterShrinkRequest {
	s.OrganizationCode = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetOwnerId(v int64) *CreateSmsAuthorizationLetterShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetProxyAuthorization(v string) *CreateSmsAuthorizationLetterShrinkRequest {
	s.ProxyAuthorization = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetResourceOwnerAccount(v string) *CreateSmsAuthorizationLetterShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetResourceOwnerId(v int64) *CreateSmsAuthorizationLetterShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) SetSignListShrink(v string) *CreateSmsAuthorizationLetterShrinkRequest {
	s.SignListShrink = &v
	return s
}

func (s *CreateSmsAuthorizationLetterShrinkRequest) Validate() error {
	return dara.Validate(s)
}
