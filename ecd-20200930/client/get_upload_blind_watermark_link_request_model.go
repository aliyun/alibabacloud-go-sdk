// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUploadBlindWatermarkLinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *GetUploadBlindWatermarkLinkRequest
	GetFileName() *string
	SetRegionId(v string) *GetUploadBlindWatermarkLinkRequest
	GetRegionId() *string
}

type GetUploadBlindWatermarkLinkRequest struct {
	// The name of the blind watermark file to be uploaded.
	//
	// This parameter is required.
	//
	// example:
	//
	// watermark-demo.png
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetUploadBlindWatermarkLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUploadBlindWatermarkLinkRequest) GoString() string {
	return s.String()
}

func (s *GetUploadBlindWatermarkLinkRequest) GetFileName() *string {
	return s.FileName
}

func (s *GetUploadBlindWatermarkLinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetUploadBlindWatermarkLinkRequest) SetFileName(v string) *GetUploadBlindWatermarkLinkRequest {
	s.FileName = &v
	return s
}

func (s *GetUploadBlindWatermarkLinkRequest) SetRegionId(v string) *GetUploadBlindWatermarkLinkRequest {
	s.RegionId = &v
	return s
}

func (s *GetUploadBlindWatermarkLinkRequest) Validate() error {
	return dara.Validate(s)
}
