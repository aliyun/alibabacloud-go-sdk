// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddSmsSignRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOwnerId(v int64) *AddSmsSignRequest
	GetOwnerId() *int64
	SetRemark(v string) *AddSmsSignRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *AddSmsSignRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *AddSmsSignRequest
	GetResourceOwnerId() *int64
	SetSignFileList(v []*AddSmsSignRequestSignFileList) *AddSmsSignRequest
	GetSignFileList() []*AddSmsSignRequestSignFileList
	SetSignName(v string) *AddSmsSignRequest
	GetSignName() *string
	SetSignSource(v int32) *AddSmsSignRequest
	GetSignSource() *int32
	SetSignType(v int32) *AddSmsSignRequest
	GetSignType() *int32
}

type AddSmsSignRequest struct {
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The description of the SMS signature scenario. The description can be up to 200 characters in length.
	//
	// The description serves as reference information for signature review. A complete description helps reviewers understand your business scenario and improves review efficiency. Guidelines:
	//
	// - Provide the use scenario of your launched business.
	//
	// - Provide real-scenario SMS examples that reflect your business scenario.
	//
	// - Provide the content of variable parameters and describe the business scenario and the reason for selecting the variable attribute in detail.
	//
	// - Provide the website link of your actual business, filed domain name address, or app marketplace download link.
	//
	// - For logon scenarios, provide a test account and password.
	//
	// This parameter is required.
	//
	// example:
	//
	// The current SMS signature is used for Double 11 promotional marketing.
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The list of signature files.
	//
	// This parameter is required.
	SignFileList []*AddSmsSignRequestSignFileList `json:"SignFileList,omitempty" xml:"SignFileList,omitempty" type:"Repeated"`
	// The signature name. The signature name must comply with the [signature specifications](~~108076#section-0p8-qn8-mmy~~).
	//
	// > - Signature names are case-insensitive. For example, **Aliyun Communication*	- and **aliyun communication*	- are considered the same name.
	//
	// > - If your verification code signature and general-purpose signature have the same name, the system uses the general-purpose signature to send messages by default.
	//
	// This parameter is required.
	//
	// example:
	//
	// China Chinese Chinese.
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The source of the signature. Valid values:
	//
	// - **0**: the full name or abbreviation of an enterprise or public institution.
	//
	// - **1**: the full name or abbreviation of a website that has an Chinese Chinese Chinese Chinese filing.
	//
	// - **2**: the full name or abbreviation of an app.
	//
	// - **3**: the full name or abbreviation of an official account or mini program.
	//
	// - **4**: the full name or abbreviation of an e-commerce store.
	//
	// - **5**: the full name or abbreviation of a trademark.
	//
	// For more information about signature sources, see [Signature sources](https://www.alibabacloud.com/help/en/sms/user-guide/signature-specifications-1#section-xup-k46-yi4).
	//
	// > This operation does not support applying for signatures whose source is **Testing or Learning*	- or **Online Trial**. To apply for signatures with these sources, go to the [China Chinese Chinese console](https://dysms.console.aliyun.com/domestic/text/sign/add/qualification).
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	SignSource *int32 `json:"SignSource,omitempty" xml:"SignSource,omitempty"`
	// The type of the signature. Valid values:
	//
	// - **0**: verification code
	//
	// - **1**: general-purpose
	//
	// example:
	//
	// 1
	SignType *int32 `json:"SignType,omitempty" xml:"SignType,omitempty"`
}

func (s AddSmsSignRequest) String() string {
	return dara.Prettify(s)
}

func (s AddSmsSignRequest) GoString() string {
	return s.String()
}

func (s *AddSmsSignRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *AddSmsSignRequest) GetRemark() *string {
	return s.Remark
}

func (s *AddSmsSignRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *AddSmsSignRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *AddSmsSignRequest) GetSignFileList() []*AddSmsSignRequestSignFileList {
	return s.SignFileList
}

func (s *AddSmsSignRequest) GetSignName() *string {
	return s.SignName
}

func (s *AddSmsSignRequest) GetSignSource() *int32 {
	return s.SignSource
}

func (s *AddSmsSignRequest) GetSignType() *int32 {
	return s.SignType
}

func (s *AddSmsSignRequest) SetOwnerId(v int64) *AddSmsSignRequest {
	s.OwnerId = &v
	return s
}

func (s *AddSmsSignRequest) SetRemark(v string) *AddSmsSignRequest {
	s.Remark = &v
	return s
}

func (s *AddSmsSignRequest) SetResourceOwnerAccount(v string) *AddSmsSignRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *AddSmsSignRequest) SetResourceOwnerId(v int64) *AddSmsSignRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *AddSmsSignRequest) SetSignFileList(v []*AddSmsSignRequestSignFileList) *AddSmsSignRequest {
	s.SignFileList = v
	return s
}

func (s *AddSmsSignRequest) SetSignName(v string) *AddSmsSignRequest {
	s.SignName = &v
	return s
}

func (s *AddSmsSignRequest) SetSignSource(v int32) *AddSmsSignRequest {
	s.SignSource = &v
	return s
}

func (s *AddSmsSignRequest) SetSignType(v int32) *AddSmsSignRequest {
	s.SignType = &v
	return s
}

func (s *AddSmsSignRequest) Validate() error {
	if s.SignFileList != nil {
		for _, item := range s.SignFileList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AddSmsSignRequestSignFileList struct {
	// The Base64-encoded string of the qualification certificate file for the signature. The image cannot exceed 2 MB. In some scenarios, you must upload a certificate file when applying for a signature.
	//
	// For more information, see [File upload specifications](https://help.aliyun.com/document_detail/463316.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// R0lGODlhHAAmAKIHAKqqqsvLy0hISObm5vf394uL****
	FileContents *string `json:"FileContents,omitempty" xml:"FileContents,omitempty"`
	// The format of the certificate file for the signature. You can upload multiple images. Supported plaintext formats are JPG, PNG, GIF, and JPEG. In some scenarios, you must upload a certificate file when applying for a signature.
	//
	// > If the signature is used by others or the signature source of a user who has completed verify your identity - Individual account is an enterprise or public institution name, you must also upload a certificate file and a delegate authorization letter. For details, see [Certificate files](https://help.aliyun.com/document_detail/108076.html) and [Letter of authorization](https://help.aliyun.com/document_detail/56741.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// jpg
	FileSuffix *string `json:"FileSuffix,omitempty" xml:"FileSuffix,omitempty"`
}

func (s AddSmsSignRequestSignFileList) String() string {
	return dara.Prettify(s)
}

func (s AddSmsSignRequestSignFileList) GoString() string {
	return s.String()
}

func (s *AddSmsSignRequestSignFileList) GetFileContents() *string {
	return s.FileContents
}

func (s *AddSmsSignRequestSignFileList) GetFileSuffix() *string {
	return s.FileSuffix
}

func (s *AddSmsSignRequestSignFileList) SetFileContents(v string) *AddSmsSignRequestSignFileList {
	s.FileContents = &v
	return s
}

func (s *AddSmsSignRequestSignFileList) SetFileSuffix(v string) *AddSmsSignRequestSignFileList {
	s.FileSuffix = &v
	return s
}

func (s *AddSmsSignRequestSignFileList) Validate() error {
	return dara.Validate(s)
}
