// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceQualityCheckRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMerchantUserId(v string) *FaceQualityCheckRequest
	GetMerchantUserId() *string
	SetSourceFacePicture(v string) *FaceQualityCheckRequest
	GetSourceFacePicture() *string
	SetSourceFacePictureFile(v string) *FaceQualityCheckRequest
	GetSourceFacePictureFile() *string
	SetSourceFacePictureUrl(v string) *FaceQualityCheckRequest
	GetSourceFacePictureUrl() *string
}

type FaceQualityCheckRequest struct {
	// The custom user ID or another identifier that can identify a specific user, such as a phone number or email address. Desensitize the value of this field in advance, such as by hashing the value.
	//
	// example:
	//
	// 123456789
	MerchantUserId *string `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	// The Base64-encoded string of the photo. If you use Base64 encoding to pass the face photo, check the photo size and do not upload excessively large photos.
	//
	// example:
	//
	// base64
	SourceFacePicture *string `json:"SourceFacePicture,omitempty" xml:"SourceFacePicture,omitempty"`
	// The face image file transmitted as a file stream.
	//
	// example:
	//
	// InputStream
	SourceFacePictureFile *string `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	// The URL of the face image. The URL must be a publicly accessible HTTP or HTTPS link.
	//
	// example:
	//
	// https://***face1.jpeg
	SourceFacePictureUrl *string `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
}

func (s FaceQualityCheckRequest) String() string {
	return dara.Prettify(s)
}

func (s FaceQualityCheckRequest) GoString() string {
	return s.String()
}

func (s *FaceQualityCheckRequest) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *FaceQualityCheckRequest) GetSourceFacePicture() *string {
	return s.SourceFacePicture
}

func (s *FaceQualityCheckRequest) GetSourceFacePictureFile() *string {
	return s.SourceFacePictureFile
}

func (s *FaceQualityCheckRequest) GetSourceFacePictureUrl() *string {
	return s.SourceFacePictureUrl
}

func (s *FaceQualityCheckRequest) SetMerchantUserId(v string) *FaceQualityCheckRequest {
	s.MerchantUserId = &v
	return s
}

func (s *FaceQualityCheckRequest) SetSourceFacePicture(v string) *FaceQualityCheckRequest {
	s.SourceFacePicture = &v
	return s
}

func (s *FaceQualityCheckRequest) SetSourceFacePictureFile(v string) *FaceQualityCheckRequest {
	s.SourceFacePictureFile = &v
	return s
}

func (s *FaceQualityCheckRequest) SetSourceFacePictureUrl(v string) *FaceQualityCheckRequest {
	s.SourceFacePictureUrl = &v
	return s
}

func (s *FaceQualityCheckRequest) Validate() error {
	return dara.Validate(s)
}
