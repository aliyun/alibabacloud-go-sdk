// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iFaceCompareV2AdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFacePictureQualityCheck(v string) *FaceCompareV2AdvanceRequest
	GetFacePictureQualityCheck() *string
	SetFaceQualityCheck(v string) *FaceCompareV2AdvanceRequest
	GetFaceQualityCheck() *string
	SetMerchantBizId(v string) *FaceCompareV2AdvanceRequest
	GetMerchantBizId() *string
	SetSceneId(v string) *FaceCompareV2AdvanceRequest
	GetSceneId() *string
	SetSourceFacePicture(v string) *FaceCompareV2AdvanceRequest
	GetSourceFacePicture() *string
	SetSourceFacePictureFileObject(v io.Reader) *FaceCompareV2AdvanceRequest
	GetSourceFacePictureFileObject() io.Reader
	SetSourceFacePictureUrl(v string) *FaceCompareV2AdvanceRequest
	GetSourceFacePictureUrl() *string
	SetTargetFacePicture(v string) *FaceCompareV2AdvanceRequest
	GetTargetFacePicture() *string
	SetTargetFacePictureFileObject(v io.Reader) *FaceCompareV2AdvanceRequest
	GetTargetFacePictureFileObject() io.Reader
	SetTargetFacePictureUrl(v string) *FaceCompareV2AdvanceRequest
	GetTargetFacePictureUrl() *string
}

type FaceCompareV2AdvanceRequest struct {
	// Specifies whether to enable quality check for the input face image.
	//
	// 	Danger: **[Deprecated]**</danger>
	//
	// example:
	//
	// N
	FacePictureQualityCheck *string `json:"FacePictureQualityCheck,omitempty" xml:"FacePictureQualityCheck,omitempty"`
	// The face quality check.
	//
	// example:
	//
	// Y
	FaceQualityCheck *string `json:"FaceQualityCheck,omitempty" xml:"FaceQualityCheck,omitempty"`
	// The custom unique business identifier on the merchant side, which is used for subsequent troubleshooting. It supports a combination of letters and digits, with a maximum length of 32 characters. Ensure that the value is unique.
	//
	// example:
	//
	// e0c34a77f5ac40a5aa5e6ed20c353888
	MerchantBizId *string `json:"MerchantBizId,omitempty" xml:"MerchantBizId,omitempty"`
	SceneId       *string `json:"SceneId,omitempty" xml:"SceneId,omitempty"`
	// The Base64-encoded portrait photo.
	//
	// Note
	//
	// - If you use this method to pass the face image, check the image size and do not pass oversized images.
	//
	// - Specify only one of the following parameters: SourceFacePicture, SourceFacePictureUrl, and SourceFacePictureFile.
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
	// The HTTPS or HTTP URL of the face image.
	//
	// example:
	//
	// https://***face1.jpeg
	SourceFacePictureUrl *string `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
	// The Base64-encoded reference photo.
	//
	// Note
	//
	// - If you use this method to pass the reference photo, check the photo size and do not pass oversized photos.
	//
	// - Specify only one of the following parameters: TargetFacePicture, TargetFacePictureUrl, and TargetFacePictureFile.
	//
	// example:
	//
	// base64
	TargetFacePicture *string `json:"TargetFacePicture,omitempty" xml:"TargetFacePicture,omitempty"`
	// The file stream of the reference face image.
	//
	// example:
	//
	// InputStream
	TargetFacePictureFileObject io.Reader `json:"TargetFacePictureFile,omitempty" xml:"TargetFacePictureFile,omitempty"`
	// The HTTPS or HTTP URL of the reference face image.
	//
	// example:
	//
	// https://***face2.jpeg
	TargetFacePictureUrl *string `json:"TargetFacePictureUrl,omitempty" xml:"TargetFacePictureUrl,omitempty"`
}

func (s FaceCompareV2AdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s FaceCompareV2AdvanceRequest) GoString() string {
	return s.String()
}

func (s *FaceCompareV2AdvanceRequest) GetFacePictureQualityCheck() *string {
	return s.FacePictureQualityCheck
}

func (s *FaceCompareV2AdvanceRequest) GetFaceQualityCheck() *string {
	return s.FaceQualityCheck
}

func (s *FaceCompareV2AdvanceRequest) GetMerchantBizId() *string {
	return s.MerchantBizId
}

func (s *FaceCompareV2AdvanceRequest) GetSceneId() *string {
	return s.SceneId
}

func (s *FaceCompareV2AdvanceRequest) GetSourceFacePicture() *string {
	return s.SourceFacePicture
}

func (s *FaceCompareV2AdvanceRequest) GetSourceFacePictureFileObject() io.Reader {
	return s.SourceFacePictureFileObject
}

func (s *FaceCompareV2AdvanceRequest) GetSourceFacePictureUrl() *string {
	return s.SourceFacePictureUrl
}

func (s *FaceCompareV2AdvanceRequest) GetTargetFacePicture() *string {
	return s.TargetFacePicture
}

func (s *FaceCompareV2AdvanceRequest) GetTargetFacePictureFileObject() io.Reader {
	return s.TargetFacePictureFileObject
}

func (s *FaceCompareV2AdvanceRequest) GetTargetFacePictureUrl() *string {
	return s.TargetFacePictureUrl
}

func (s *FaceCompareV2AdvanceRequest) SetFacePictureQualityCheck(v string) *FaceCompareV2AdvanceRequest {
	s.FacePictureQualityCheck = &v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetFaceQualityCheck(v string) *FaceCompareV2AdvanceRequest {
	s.FaceQualityCheck = &v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetMerchantBizId(v string) *FaceCompareV2AdvanceRequest {
	s.MerchantBizId = &v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetSceneId(v string) *FaceCompareV2AdvanceRequest {
	s.SceneId = &v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetSourceFacePicture(v string) *FaceCompareV2AdvanceRequest {
	s.SourceFacePicture = &v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetSourceFacePictureFileObject(v io.Reader) *FaceCompareV2AdvanceRequest {
	s.SourceFacePictureFileObject = v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetSourceFacePictureUrl(v string) *FaceCompareV2AdvanceRequest {
	s.SourceFacePictureUrl = &v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetTargetFacePicture(v string) *FaceCompareV2AdvanceRequest {
	s.TargetFacePicture = &v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetTargetFacePictureFileObject(v io.Reader) *FaceCompareV2AdvanceRequest {
	s.TargetFacePictureFileObject = v
	return s
}

func (s *FaceCompareV2AdvanceRequest) SetTargetFacePictureUrl(v string) *FaceCompareV2AdvanceRequest {
	s.TargetFacePictureUrl = &v
	return s
}

func (s *FaceCompareV2AdvanceRequest) Validate() error {
	return dara.Validate(s)
}
