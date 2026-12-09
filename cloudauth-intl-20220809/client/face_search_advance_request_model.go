// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iFaceSearchAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFaceGroupCodes(v string) *FaceSearchAdvanceRequest
	GetFaceGroupCodes() *string
	SetFaceQualityCheck(v string) *FaceSearchAdvanceRequest
	GetFaceQualityCheck() *string
	SetMerchantUserId(v string) *FaceSearchAdvanceRequest
	GetMerchantUserId() *string
	SetReturnFaces(v string) *FaceSearchAdvanceRequest
	GetReturnFaces() *string
	SetSourceFacePicture(v string) *FaceSearchAdvanceRequest
	GetSourceFacePicture() *string
	SetSourceFacePictureFileObject(v io.Reader) *FaceSearchAdvanceRequest
	GetSourceFacePictureFileObject() io.Reader
	SetSourceFacePictureUrl(v string) *FaceSearchAdvanceRequest
	GetSourceFacePictureUrl() *string
}

type FaceSearchAdvanceRequest struct {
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
	SourceFacePictureFileObject io.Reader `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	// The URL of the face image. The URL must be a publicly accessible HTTPS link.
	//
	// example:
	//
	// https://***face1.jpeg
	SourceFacePictureUrl *string `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
}

func (s FaceSearchAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s FaceSearchAdvanceRequest) GoString() string {
	return s.String()
}

func (s *FaceSearchAdvanceRequest) GetFaceGroupCodes() *string {
	return s.FaceGroupCodes
}

func (s *FaceSearchAdvanceRequest) GetFaceQualityCheck() *string {
	return s.FaceQualityCheck
}

func (s *FaceSearchAdvanceRequest) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *FaceSearchAdvanceRequest) GetReturnFaces() *string {
	return s.ReturnFaces
}

func (s *FaceSearchAdvanceRequest) GetSourceFacePicture() *string {
	return s.SourceFacePicture
}

func (s *FaceSearchAdvanceRequest) GetSourceFacePictureFileObject() io.Reader {
	return s.SourceFacePictureFileObject
}

func (s *FaceSearchAdvanceRequest) GetSourceFacePictureUrl() *string {
	return s.SourceFacePictureUrl
}

func (s *FaceSearchAdvanceRequest) SetFaceGroupCodes(v string) *FaceSearchAdvanceRequest {
	s.FaceGroupCodes = &v
	return s
}

func (s *FaceSearchAdvanceRequest) SetFaceQualityCheck(v string) *FaceSearchAdvanceRequest {
	s.FaceQualityCheck = &v
	return s
}

func (s *FaceSearchAdvanceRequest) SetMerchantUserId(v string) *FaceSearchAdvanceRequest {
	s.MerchantUserId = &v
	return s
}

func (s *FaceSearchAdvanceRequest) SetReturnFaces(v string) *FaceSearchAdvanceRequest {
	s.ReturnFaces = &v
	return s
}

func (s *FaceSearchAdvanceRequest) SetSourceFacePicture(v string) *FaceSearchAdvanceRequest {
	s.SourceFacePicture = &v
	return s
}

func (s *FaceSearchAdvanceRequest) SetSourceFacePictureFileObject(v io.Reader) *FaceSearchAdvanceRequest {
	s.SourceFacePictureFileObject = v
	return s
}

func (s *FaceSearchAdvanceRequest) SetSourceFacePictureUrl(v string) *FaceSearchAdvanceRequest {
	s.SourceFacePictureUrl = &v
	return s
}

func (s *FaceSearchAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
