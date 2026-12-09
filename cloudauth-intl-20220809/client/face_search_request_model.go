// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceSearchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFaceGroupCodes(v string) *FaceSearchRequest
	GetFaceGroupCodes() *string
	SetFaceQualityCheck(v string) *FaceSearchRequest
	GetFaceQualityCheck() *string
	SetMerchantUserId(v string) *FaceSearchRequest
	GetMerchantUserId() *string
	SetReturnFaces(v string) *FaceSearchRequest
	GetReturnFaces() *string
	SetSourceFacePicture(v string) *FaceSearchRequest
	GetSourceFacePicture() *string
	SetSourceFacePictureFile(v string) *FaceSearchRequest
	GetSourceFacePictureFile() *string
	SetSourceFacePictureUrl(v string) *FaceSearchRequest
	GetSourceFacePictureUrl() *string
}

type FaceSearchRequest struct {
	// The codes of the face databases created in the console. You can query up to 10 face databases at a time. Separate multiple face database codes with commas.
	//
	// This parameter is required.
	//
	// example:
	//
	// shopk1ixr2
	FaceGroupCodes *string `json:"FaceGroupCodes,omitempty" xml:"FaceGroupCodes,omitempty"`
	// Specifies whether to enable the face quality check feature. By default, this feature is disabled. Valid values:
	//
	// - N: disabled
	//
	// - Y: enabled
	//
	// example:
	//
	// Y
	FaceQualityCheck *string `json:"FaceQualityCheck,omitempty" xml:"FaceQualityCheck,omitempty"`
	// The custom user identifier defined by the merchant, or other identifiers that can identify the user, such as a phone number or email address. Desensitize or hash this field in advance.
	//
	// example:
	//
	// 123456789
	MerchantUserId *string `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	// The number of faces to return when multiple faces exceed the matching threshold.
	//
	// - Default value: 1.
	//
	// - Maximum value: 5.
	//
	// example:
	//
	// 1
	ReturnFaces *string `json:"ReturnFaces,omitempty" xml:"ReturnFaces,omitempty"`
	// The Base64-encoded string of the image. If you pass the face image as a Base64-encoded string, check the image size and do not upload oversized images.
	//
	// example:
	//
	// base64
	SourceFacePicture *string `json:"SourceFacePicture,omitempty" xml:"SourceFacePicture,omitempty"`
	// The file stream of the face image.
	//
	// example:
	//
	// InputStream
	SourceFacePictureFile *string `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	// The URL of the face image. The URL must be a publicly accessible HTTPS link.
	//
	// example:
	//
	// https://***face1.jpeg
	SourceFacePictureUrl *string `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
}

func (s FaceSearchRequest) String() string {
	return dara.Prettify(s)
}

func (s FaceSearchRequest) GoString() string {
	return s.String()
}

func (s *FaceSearchRequest) GetFaceGroupCodes() *string {
	return s.FaceGroupCodes
}

func (s *FaceSearchRequest) GetFaceQualityCheck() *string {
	return s.FaceQualityCheck
}

func (s *FaceSearchRequest) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *FaceSearchRequest) GetReturnFaces() *string {
	return s.ReturnFaces
}

func (s *FaceSearchRequest) GetSourceFacePicture() *string {
	return s.SourceFacePicture
}

func (s *FaceSearchRequest) GetSourceFacePictureFile() *string {
	return s.SourceFacePictureFile
}

func (s *FaceSearchRequest) GetSourceFacePictureUrl() *string {
	return s.SourceFacePictureUrl
}

func (s *FaceSearchRequest) SetFaceGroupCodes(v string) *FaceSearchRequest {
	s.FaceGroupCodes = &v
	return s
}

func (s *FaceSearchRequest) SetFaceQualityCheck(v string) *FaceSearchRequest {
	s.FaceQualityCheck = &v
	return s
}

func (s *FaceSearchRequest) SetMerchantUserId(v string) *FaceSearchRequest {
	s.MerchantUserId = &v
	return s
}

func (s *FaceSearchRequest) SetReturnFaces(v string) *FaceSearchRequest {
	s.ReturnFaces = &v
	return s
}

func (s *FaceSearchRequest) SetSourceFacePicture(v string) *FaceSearchRequest {
	s.SourceFacePicture = &v
	return s
}

func (s *FaceSearchRequest) SetSourceFacePictureFile(v string) *FaceSearchRequest {
	s.SourceFacePictureFile = &v
	return s
}

func (s *FaceSearchRequest) SetSourceFacePictureUrl(v string) *FaceSearchRequest {
	s.SourceFacePictureUrl = &v
	return s
}

func (s *FaceSearchRequest) Validate() error {
	return dara.Validate(s)
}
