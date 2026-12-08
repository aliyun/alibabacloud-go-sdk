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
	// This parameter is required.
	FaceGroupCodes *string `json:"FaceGroupCodes,omitempty" xml:"FaceGroupCodes,omitempty"`
	// example:
	//
	// Y
	FaceQualityCheck            *string   `json:"FaceQualityCheck,omitempty" xml:"FaceQualityCheck,omitempty"`
	MerchantUserId              *string   `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	ReturnFaces                 *string   `json:"ReturnFaces,omitempty" xml:"ReturnFaces,omitempty"`
	SourceFacePicture           *string   `json:"SourceFacePicture,omitempty" xml:"SourceFacePicture,omitempty"`
	SourceFacePictureFileObject io.Reader `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	SourceFacePictureUrl        *string   `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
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
