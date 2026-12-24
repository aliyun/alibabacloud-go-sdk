// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceLivenessV2Request interface {
	dara.Model
	String() string
	GoString() string
	SetFaceAttributeCheck(v string) *FaceLivenessV2Request
	GetFaceAttributeCheck() *string
	SetFacePictureBase64(v string) *FaceLivenessV2Request
	GetFacePictureBase64() *string
	SetFacePictureFile(v string) *FaceLivenessV2Request
	GetFacePictureFile() *string
	SetFacePictureUrl(v string) *FaceLivenessV2Request
	GetFacePictureUrl() *string
	SetFaceQualityCheck(v string) *FaceLivenessV2Request
	GetFaceQualityCheck() *string
	SetMerchantBizId(v string) *FaceLivenessV2Request
	GetMerchantBizId() *string
	SetMerchantUserId(v string) *FaceLivenessV2Request
	GetMerchantUserId() *string
	SetProductCode(v string) *FaceLivenessV2Request
	GetProductCode() *string
	SetSceneId(v string) *FaceLivenessV2Request
	GetSceneId() *string
}

type FaceLivenessV2Request struct {
	// Specifies whether to detect face attributes.
	//
	// example:
	//
	// Y
	FaceAttributeCheck *string `json:"FaceAttributeCheck,omitempty" xml:"FaceAttributeCheck,omitempty"`
	// The Base64-encoded face image.
	//
	// Note
	//
	// - If you choose this method to pass the face image, check the image size and do not pass oversized images.
	//
	// - Specify only one of the following parameters: FacePictureBase64, FacePictureUrl, and FacePictureFile.
	//
	// example:
	//
	// Base64
	FacePictureBase64 *string `json:"FacePictureBase64,omitempty" xml:"FacePictureBase64,omitempty"`
	// The file stream of the face photo.
	//
	// example:
	//
	// InputStream
	FacePictureFile *string `json:"FacePictureFile,omitempty" xml:"FacePictureFile,omitempty"`
	// The URL of the face photo. The URL must be a publicly accessible HTTPS link.
	//
	// example:
	//
	// https://***
	FacePictureUrl *string `json:"FacePictureUrl,omitempty" xml:"FacePictureUrl,omitempty"`
	// Specifies whether to check the quality of the face image. Valid values:
	//
	// - Y: enabled
	//
	// - N: disabled (default)
	//
	// example:
	//
	// Y
	FaceQualityCheck *string `json:"FaceQualityCheck,omitempty" xml:"FaceQualityCheck,omitempty"`
	// The custom unique business identifier on the merchant side, which is used for subsequent troubleshooting. The value can contain letters and digits and must be up to 32 characters in length. Make sure that the value is unique.
	//
	// example:
	//
	// e0c34a***353888
	MerchantBizId *string `json:"MerchantBizId,omitempty" xml:"MerchantBizId,omitempty"`
	// The custom user ID or another identifier that can identify a specific user, such as a mobile phone number or an email address. Desensitize the value of this field in advance, such as by hashing the value.
	//
	// example:
	//
	// 123456789
	MerchantUserId *string `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	// The product solution to be integrated. Valid values: FACE_LIVENESS_MIN_PRO and FACE_LIVENESS_MIN.
	//
	// This parameter is required.
	//
	// example:
	//
	// FACE_LIVENESS_MIN_PRO
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	SceneId     *string `json:"SceneId,omitempty" xml:"SceneId,omitempty"`
}

func (s FaceLivenessV2Request) String() string {
	return dara.Prettify(s)
}

func (s FaceLivenessV2Request) GoString() string {
	return s.String()
}

func (s *FaceLivenessV2Request) GetFaceAttributeCheck() *string {
	return s.FaceAttributeCheck
}

func (s *FaceLivenessV2Request) GetFacePictureBase64() *string {
	return s.FacePictureBase64
}

func (s *FaceLivenessV2Request) GetFacePictureFile() *string {
	return s.FacePictureFile
}

func (s *FaceLivenessV2Request) GetFacePictureUrl() *string {
	return s.FacePictureUrl
}

func (s *FaceLivenessV2Request) GetFaceQualityCheck() *string {
	return s.FaceQualityCheck
}

func (s *FaceLivenessV2Request) GetMerchantBizId() *string {
	return s.MerchantBizId
}

func (s *FaceLivenessV2Request) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *FaceLivenessV2Request) GetProductCode() *string {
	return s.ProductCode
}

func (s *FaceLivenessV2Request) GetSceneId() *string {
	return s.SceneId
}

func (s *FaceLivenessV2Request) SetFaceAttributeCheck(v string) *FaceLivenessV2Request {
	s.FaceAttributeCheck = &v
	return s
}

func (s *FaceLivenessV2Request) SetFacePictureBase64(v string) *FaceLivenessV2Request {
	s.FacePictureBase64 = &v
	return s
}

func (s *FaceLivenessV2Request) SetFacePictureFile(v string) *FaceLivenessV2Request {
	s.FacePictureFile = &v
	return s
}

func (s *FaceLivenessV2Request) SetFacePictureUrl(v string) *FaceLivenessV2Request {
	s.FacePictureUrl = &v
	return s
}

func (s *FaceLivenessV2Request) SetFaceQualityCheck(v string) *FaceLivenessV2Request {
	s.FaceQualityCheck = &v
	return s
}

func (s *FaceLivenessV2Request) SetMerchantBizId(v string) *FaceLivenessV2Request {
	s.MerchantBizId = &v
	return s
}

func (s *FaceLivenessV2Request) SetMerchantUserId(v string) *FaceLivenessV2Request {
	s.MerchantUserId = &v
	return s
}

func (s *FaceLivenessV2Request) SetProductCode(v string) *FaceLivenessV2Request {
	s.ProductCode = &v
	return s
}

func (s *FaceLivenessV2Request) SetSceneId(v string) *FaceLivenessV2Request {
	s.SceneId = &v
	return s
}

func (s *FaceLivenessV2Request) Validate() error {
	return dara.Validate(s)
}
