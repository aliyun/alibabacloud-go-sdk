// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImAuditRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizType(v string) *ImAuditRequest
	GetBizType() *string
	SetContents(v string) *ImAuditRequest
	GetContents() *string
	SetImages(v string) *ImAuditRequest
	GetImages() *string
	SetOwnerId(v int64) *ImAuditRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *ImAuditRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ImAuditRequest
	GetResourceOwnerId() *int64
	SetScenes(v string) *ImAuditRequest
	GetScenes() *string
}

type ImAuditRequest struct {
	// The business type. Default value: public configuration.
	//
	// example:
	//
	// 139440480445****
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The JSON array of text content. This is a user-defined array. By default, a maximum of five text segments are processed. Each text segment can contain up to 10,000 characters, including punctuation marks. Specify at least one of the Images and Contents parameters.
	//
	// example:
	//
	// ["Hello","Who are you","Where am I"]
	Contents *string `json:"Contents,omitempty" xml:"Contents,omitempty"`
	// The JSON array of image URLs. By default, a maximum of five images are processed. You can obtain the URLs by choosing **MPS console*	- > **media management*	- > **media list**. Specify at least one of the Images and Contents parameters. The image files to be moderated must meet the following limits. Otherwise, the job may fail:
	//
	// - The size of an image does not exceed 20 MB, the height or width does not exceed 30,000 pixels, and the total number of pixels does not exceed 250 million.
	//
	// - (Recommended) The resolution of an image is no less than 256 × 256 pixels. A low resolution may affect the moderation results.
	Images               *string `json:"Images,omitempty" xml:"Images,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The moderation scenarios. You can specify multiple scenarios and separate them with commas (,). For example, {"porn","terrorism"} indicates that the images are moderated for both pornographic content and terrorist and political content. Valid values:
	//
	// - porn: intelligent detection of pornographic content in images.
	//
	// - terrorism: detection of terrorist and political content in images.
	//
	// - ad: detection of ad violations in images and text.
	//
	// - qrcode: detection of QR codes in images.
	//
	// - live: detection of undesirable scenes in images.
	//
	// - logo: detection of logos in images.
	//
	// - antispam: text anti-spam. This value applies only to text.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["porn","terrorism","ad"]
	Scenes *string `json:"Scenes,omitempty" xml:"Scenes,omitempty"`
}

func (s ImAuditRequest) String() string {
	return dara.Prettify(s)
}

func (s ImAuditRequest) GoString() string {
	return s.String()
}

func (s *ImAuditRequest) GetBizType() *string {
	return s.BizType
}

func (s *ImAuditRequest) GetContents() *string {
	return s.Contents
}

func (s *ImAuditRequest) GetImages() *string {
	return s.Images
}

func (s *ImAuditRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ImAuditRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ImAuditRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ImAuditRequest) GetScenes() *string {
	return s.Scenes
}

func (s *ImAuditRequest) SetBizType(v string) *ImAuditRequest {
	s.BizType = &v
	return s
}

func (s *ImAuditRequest) SetContents(v string) *ImAuditRequest {
	s.Contents = &v
	return s
}

func (s *ImAuditRequest) SetImages(v string) *ImAuditRequest {
	s.Images = &v
	return s
}

func (s *ImAuditRequest) SetOwnerId(v int64) *ImAuditRequest {
	s.OwnerId = &v
	return s
}

func (s *ImAuditRequest) SetResourceOwnerAccount(v string) *ImAuditRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ImAuditRequest) SetResourceOwnerId(v int64) *ImAuditRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ImAuditRequest) SetScenes(v string) *ImAuditRequest {
	s.Scenes = &v
	return s
}

func (s *ImAuditRequest) Validate() error {
	return dara.Validate(s)
}
