// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceAttributeCheckRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMerchantUserId(v string) *FaceAttributeCheckRequest
	GetMerchantUserId() *string
	SetSourceFacePicture(v string) *FaceAttributeCheckRequest
	GetSourceFacePicture() *string
	SetSourceFacePictureFile(v string) *FaceAttributeCheckRequest
	GetSourceFacePictureFile() *string
	SetSourceFacePictureUrl(v string) *FaceAttributeCheckRequest
	GetSourceFacePictureUrl() *string
}

type FaceAttributeCheckRequest struct {
	// The custom user ID or another identifier that identifies a specific user, such as a phone number or email address. Mask the value of this field in advance, such as by hashing the value.
	//
	// example:
	//
	// 123456789
	MerchantUserId *string `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	// The Base64-encoded image. If you pass the face image by using Base64 encoding, check the image size and do not pass oversized images.
	//
	// example:
	//
	// base64
	SourceFacePicture *string `json:"SourceFacePicture,omitempty" xml:"SourceFacePicture,omitempty"`
	// The portrait image, transmitted as a file stream.
	//
	// example:
	//
	// InputStream
	SourceFacePictureFile *string `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	// The URL of the portrait image, which must be an HTTP or HTTPS link accessible over the Internet.
	//
	// example:
	//
	// https://***face1.jpeg
	SourceFacePictureUrl *string `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
}

func (s FaceAttributeCheckRequest) String() string {
	return dara.Prettify(s)
}

func (s FaceAttributeCheckRequest) GoString() string {
	return s.String()
}

func (s *FaceAttributeCheckRequest) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *FaceAttributeCheckRequest) GetSourceFacePicture() *string {
	return s.SourceFacePicture
}

func (s *FaceAttributeCheckRequest) GetSourceFacePictureFile() *string {
	return s.SourceFacePictureFile
}

func (s *FaceAttributeCheckRequest) GetSourceFacePictureUrl() *string {
	return s.SourceFacePictureUrl
}

func (s *FaceAttributeCheckRequest) SetMerchantUserId(v string) *FaceAttributeCheckRequest {
	s.MerchantUserId = &v
	return s
}

func (s *FaceAttributeCheckRequest) SetSourceFacePicture(v string) *FaceAttributeCheckRequest {
	s.SourceFacePicture = &v
	return s
}

func (s *FaceAttributeCheckRequest) SetSourceFacePictureFile(v string) *FaceAttributeCheckRequest {
	s.SourceFacePictureFile = &v
	return s
}

func (s *FaceAttributeCheckRequest) SetSourceFacePictureUrl(v string) *FaceAttributeCheckRequest {
	s.SourceFacePictureUrl = &v
	return s
}

func (s *FaceAttributeCheckRequest) Validate() error {
	return dara.Validate(s)
}
