// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iFaceQualityCheckAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMerchantUserId(v string) *FaceQualityCheckAdvanceRequest
	GetMerchantUserId() *string
	SetSourceFacePicture(v string) *FaceQualityCheckAdvanceRequest
	GetSourceFacePicture() *string
	SetSourceFacePictureFileObject(v io.Reader) *FaceQualityCheckAdvanceRequest
	GetSourceFacePictureFileObject() io.Reader
	SetSourceFacePictureUrl(v string) *FaceQualityCheckAdvanceRequest
	GetSourceFacePictureUrl() *string
}

type FaceQualityCheckAdvanceRequest struct {
	MerchantUserId              *string   `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	SourceFacePicture           *string   `json:"SourceFacePicture,omitempty" xml:"SourceFacePicture,omitempty"`
	SourceFacePictureFileObject io.Reader `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	SourceFacePictureUrl        *string   `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
}

func (s FaceQualityCheckAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s FaceQualityCheckAdvanceRequest) GoString() string {
	return s.String()
}

func (s *FaceQualityCheckAdvanceRequest) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *FaceQualityCheckAdvanceRequest) GetSourceFacePicture() *string {
	return s.SourceFacePicture
}

func (s *FaceQualityCheckAdvanceRequest) GetSourceFacePictureFileObject() io.Reader {
	return s.SourceFacePictureFileObject
}

func (s *FaceQualityCheckAdvanceRequest) GetSourceFacePictureUrl() *string {
	return s.SourceFacePictureUrl
}

func (s *FaceQualityCheckAdvanceRequest) SetMerchantUserId(v string) *FaceQualityCheckAdvanceRequest {
	s.MerchantUserId = &v
	return s
}

func (s *FaceQualityCheckAdvanceRequest) SetSourceFacePicture(v string) *FaceQualityCheckAdvanceRequest {
	s.SourceFacePicture = &v
	return s
}

func (s *FaceQualityCheckAdvanceRequest) SetSourceFacePictureFileObject(v io.Reader) *FaceQualityCheckAdvanceRequest {
	s.SourceFacePictureFileObject = v
	return s
}

func (s *FaceQualityCheckAdvanceRequest) SetSourceFacePictureUrl(v string) *FaceQualityCheckAdvanceRequest {
	s.SourceFacePictureUrl = &v
	return s
}

func (s *FaceQualityCheckAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
