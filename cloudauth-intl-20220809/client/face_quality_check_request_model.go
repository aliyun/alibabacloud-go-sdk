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
	MerchantUserId        *string `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	SourceFacePicture     *string `json:"SourceFacePicture,omitempty" xml:"SourceFacePicture,omitempty"`
	SourceFacePictureFile *string `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	SourceFacePictureUrl  *string `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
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
