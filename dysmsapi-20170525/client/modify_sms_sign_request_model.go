// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySmsSignRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOwnerId(v int64) *ModifySmsSignRequest
	GetOwnerId() *int64
	SetRemark(v string) *ModifySmsSignRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *ModifySmsSignRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifySmsSignRequest
	GetResourceOwnerId() *int64
	SetSignFileList(v []*ModifySmsSignRequestSignFileList) *ModifySmsSignRequest
	GetSignFileList() []*ModifySmsSignRequestSignFileList
	SetSignName(v string) *ModifySmsSignRequest
	GetSignName() *string
	SetSignSource(v int32) *ModifySmsSignRequest
	GetSignSource() *int32
	SetSignType(v int32) *ModifySmsSignRequest
	GetSignType() *int32
}

type ModifySmsSignRequest struct {
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The description of the SMS signature application. The description cannot exceed 200 characters in length.
	//
	// This description provides reference information for the signature review. A comprehensive application description helps reviewers understand your business scenarios and improves review efficiency. Guidelines:
	//
	// - You can provide the usage scenarios of your launched business.
	//
	// - You can provide SMS message examples in real scenarios to demonstrate your business scenarios.
	//
	// - You can provide the parameter values of variables to describe the business usage scenarios in detail and explain the reasons for choosing the variable attributes.
	//
	// - You can provide the website URL of your actual business, the filed domain name address, the download URL in the app marketplace, and more.
	//
	// - For logon scenarios, you can provide a test account and password.
	//
	// This parameter is required.
	//
	// example:
	//
	// The current SMS signature is used for Double 11 shopping festival promotion and marketing
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The list of signature files.
	//
	// This parameter is required.
	SignFileList []*ModifySmsSignRequestSignFileList `json:"SignFileList,omitempty" xml:"SignFileList,omitempty" type:"Repeated"`
	// The name of the signature.
	//
	// > You can modify approved signatures, but you cannot modify the signature name. A modified signature must pass the review again before it can be used. Before the review of the modified signature is complete, the original signature cannot be used normally.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The source of the signature. Valid values:
	//
	// - **0**: the full name or abbreviation of an enterprise or institution
	//
	// - **1**: the full name or abbreviation of a website that has an ICP filing from the MIIT
	//
	// - **2**: the full name or abbreviation of an app
	//
	// - **3**: the full name or abbreviation of a WeChat official account or mini program
	//
	// - **4**: the full name or abbreviation of an e-commerce platform store name
	//
	// - **5**: the full name or abbreviation of a trademark name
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
	// - **1**: general
	//
	// example:
	//
	// 1
	SignType *int32 `json:"SignType,omitempty" xml:"SignType,omitempty"`
}

func (s ModifySmsSignRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySmsSignRequest) GoString() string {
	return s.String()
}

func (s *ModifySmsSignRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifySmsSignRequest) GetRemark() *string {
	return s.Remark
}

func (s *ModifySmsSignRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifySmsSignRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifySmsSignRequest) GetSignFileList() []*ModifySmsSignRequestSignFileList {
	return s.SignFileList
}

func (s *ModifySmsSignRequest) GetSignName() *string {
	return s.SignName
}

func (s *ModifySmsSignRequest) GetSignSource() *int32 {
	return s.SignSource
}

func (s *ModifySmsSignRequest) GetSignType() *int32 {
	return s.SignType
}

func (s *ModifySmsSignRequest) SetOwnerId(v int64) *ModifySmsSignRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifySmsSignRequest) SetRemark(v string) *ModifySmsSignRequest {
	s.Remark = &v
	return s
}

func (s *ModifySmsSignRequest) SetResourceOwnerAccount(v string) *ModifySmsSignRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifySmsSignRequest) SetResourceOwnerId(v int64) *ModifySmsSignRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifySmsSignRequest) SetSignFileList(v []*ModifySmsSignRequestSignFileList) *ModifySmsSignRequest {
	s.SignFileList = v
	return s
}

func (s *ModifySmsSignRequest) SetSignName(v string) *ModifySmsSignRequest {
	s.SignName = &v
	return s
}

func (s *ModifySmsSignRequest) SetSignSource(v int32) *ModifySmsSignRequest {
	s.SignSource = &v
	return s
}

func (s *ModifySmsSignRequest) SetSignType(v int32) *ModifySmsSignRequest {
	s.SignType = &v
	return s
}

func (s *ModifySmsSignRequest) Validate() error {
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

type ModifySmsSignRequestSignFileList struct {
	// The string of character data obtained after Base64 encoding of the plaintext certificate file for the signature. The image size cannot exceed 2 MB.
	//
	// In some scenarios, you must upload a certificate file when you apply for a signature. For more information, see [SMS signature specifications](https://help.aliyun.com/document_detail/108076.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// R0lGODlhHAAmAKIHAKqqqsvLy0hISObm5vf394uLiwAA
	FileContents *string `json:"FileContents,omitempty" xml:"FileContents,omitempty"`
	// The format of the supporting documents for the signature. You can upload multiple images. Supported image formats include JPG, PNG, GIF, and JPEG.
	//
	// In some scenarios, you must upload supporting documents when applying for a signature. For more information, see [SMS signature specifications](https://help.aliyun.com/document_detail/108076.html).
	//
	// > If the signature is intended for use by third parties, or if the source of a signature for personal use by an individually authenticated user is an enterprise or institution name, you must also upload supporting documents and a letter of authorization. For more information, see [Supporting documents](https://help.aliyun.com/document_detail/108076.html) and [Letter of authorization](https://help.aliyun.com/document_detail/56741.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// jpg
	FileSuffix *string `json:"FileSuffix,omitempty" xml:"FileSuffix,omitempty"`
}

func (s ModifySmsSignRequestSignFileList) String() string {
	return dara.Prettify(s)
}

func (s ModifySmsSignRequestSignFileList) GoString() string {
	return s.String()
}

func (s *ModifySmsSignRequestSignFileList) GetFileContents() *string {
	return s.FileContents
}

func (s *ModifySmsSignRequestSignFileList) GetFileSuffix() *string {
	return s.FileSuffix
}

func (s *ModifySmsSignRequestSignFileList) SetFileContents(v string) *ModifySmsSignRequestSignFileList {
	s.FileContents = &v
	return s
}

func (s *ModifySmsSignRequestSignFileList) SetFileSuffix(v string) *ModifySmsSignRequestSignFileList {
	s.FileSuffix = &v
	return s
}

func (s *ModifySmsSignRequestSignFileList) Validate() error {
	return dara.Validate(s)
}
