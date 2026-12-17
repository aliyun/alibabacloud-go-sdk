// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMediaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCateId(v int64) *UpdateMediaRequest
	GetCateId() *int64
	SetCoverURL(v string) *UpdateMediaRequest
	GetCoverURL() *string
	SetDescription(v string) *UpdateMediaRequest
	GetDescription() *string
	SetMediaId(v string) *UpdateMediaRequest
	GetMediaId() *string
	SetOwnerAccount(v string) *UpdateMediaRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *UpdateMediaRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *UpdateMediaRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateMediaRequest
	GetResourceOwnerId() *int64
	SetTags(v string) *UpdateMediaRequest
	GetTags() *string
	SetTitle(v string) *UpdateMediaRequest
	GetTitle() *string
}

type UpdateMediaRequest struct {
	// The category ID. The value must be an integer.
	//
	// - If you do not specify this parameter, the field is cleared.
	//
	// - The value cannot be a negative number.
	//
	// example:
	//
	// 1
	CateId *int64 `json:"CateId,omitempty" xml:"CateId,omitempty"`
	// The URL of the cover image. This is the storage address of the cover image that you want to set. You can obtain the address from the **MPS console*	- > **workflow management*	- > **media bucket*	- or the **OSS console*	- > **my access paths**.
	//
	// - The value can be up to 3,200 bytes in size.
	//
	// - The URL must comply with RFC 2396 (UTF-8 encoded and URL-encoded). For more information, see [URL encoding description](https://help.aliyun.com/document_detail/423796.html).
	//
	// example:
	//
	// http://example-bucket-****.oss-cn-hangzhou.aliyuncs.com/test****.jpg
	CoverURL *string `json:"CoverURL,omitempty" xml:"CoverURL,omitempty"`
	// The description of the media file. Chinese characters, English letters, and digits are supported.
	//
	// - If you do not specify this parameter, the field is cleared.
	//
	// - The value must be UTF-8 encoded and can be up to 1,024 bytes in size.
	//
	// example:
	//
	// example description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the media file whose basic information you want to update. You can obtain the ID from the **MPS console*	- > **media management*	- > **media list**.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3e1cd21131a94525be55acf65888****
	MediaId              *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The list of tags.
	//
	// - Separate multiple tags with commas (,). You can specify up to 16 tags.
	//
	// - Each tag can be up to 32 bytes in size.
	//
	// - The value must be UTF-8 encoded.
	//
	// example:
	//
	// tag1,tag2
	Tags *string `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// The title of the media file. Chinese characters, English letters, and digits are supported.
	//
	// - If you do not specify this parameter, the field is cleared.
	//
	// - The value must be UTF-8 encoded and can be up to 128 bytes in size.
	//
	// example:
	//
	// hello
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s UpdateMediaRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateMediaRequest) GoString() string {
	return s.String()
}

func (s *UpdateMediaRequest) GetCateId() *int64 {
	return s.CateId
}

func (s *UpdateMediaRequest) GetCoverURL() *string {
	return s.CoverURL
}

func (s *UpdateMediaRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateMediaRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *UpdateMediaRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *UpdateMediaRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateMediaRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateMediaRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateMediaRequest) GetTags() *string {
	return s.Tags
}

func (s *UpdateMediaRequest) GetTitle() *string {
	return s.Title
}

func (s *UpdateMediaRequest) SetCateId(v int64) *UpdateMediaRequest {
	s.CateId = &v
	return s
}

func (s *UpdateMediaRequest) SetCoverURL(v string) *UpdateMediaRequest {
	s.CoverURL = &v
	return s
}

func (s *UpdateMediaRequest) SetDescription(v string) *UpdateMediaRequest {
	s.Description = &v
	return s
}

func (s *UpdateMediaRequest) SetMediaId(v string) *UpdateMediaRequest {
	s.MediaId = &v
	return s
}

func (s *UpdateMediaRequest) SetOwnerAccount(v string) *UpdateMediaRequest {
	s.OwnerAccount = &v
	return s
}

func (s *UpdateMediaRequest) SetOwnerId(v int64) *UpdateMediaRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateMediaRequest) SetResourceOwnerAccount(v string) *UpdateMediaRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateMediaRequest) SetResourceOwnerId(v int64) *UpdateMediaRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateMediaRequest) SetTags(v string) *UpdateMediaRequest {
	s.Tags = &v
	return s
}

func (s *UpdateMediaRequest) SetTitle(v string) *UpdateMediaRequest {
	s.Title = &v
	return s
}

func (s *UpdateMediaRequest) Validate() error {
	return dara.Validate(s)
}
