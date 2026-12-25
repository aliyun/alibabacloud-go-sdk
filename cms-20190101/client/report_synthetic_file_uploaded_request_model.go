// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReportSyntheticFileUploadedRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *ReportSyntheticFileUploadedRequest
	GetFileName() *string
	SetFileType(v int32) *ReportSyntheticFileUploadedRequest
	GetFileType() *int32
	SetRegionId(v string) *ReportSyntheticFileUploadedRequest
	GetRegionId() *string
}

type ReportSyntheticFileUploadedRequest struct {
	// The `fileName` returned when you obtain the upload URL for the site monitoring file. Pass this value exactly as returned after the upload is complete. You must call this operation within 15 minutes after the file name is generated.
	//
	// This parameter is required.
	//
	// example:
	//
	// ca-cert_41ab6cc3-f229-48ea-91b1-3e35a90fefb0_1797984000000
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The type code of the site monitoring file. Set this parameter to `1` when you report a CA certificate file.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	FileType *int32  `json:"FileType,omitempty" xml:"FileType,omitempty"`
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ReportSyntheticFileUploadedRequest) String() string {
	return dara.Prettify(s)
}

func (s ReportSyntheticFileUploadedRequest) GoString() string {
	return s.String()
}

func (s *ReportSyntheticFileUploadedRequest) GetFileName() *string {
	return s.FileName
}

func (s *ReportSyntheticFileUploadedRequest) GetFileType() *int32 {
	return s.FileType
}

func (s *ReportSyntheticFileUploadedRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ReportSyntheticFileUploadedRequest) SetFileName(v string) *ReportSyntheticFileUploadedRequest {
	s.FileName = &v
	return s
}

func (s *ReportSyntheticFileUploadedRequest) SetFileType(v int32) *ReportSyntheticFileUploadedRequest {
	s.FileType = &v
	return s
}

func (s *ReportSyntheticFileUploadedRequest) SetRegionId(v string) *ReportSyntheticFileUploadedRequest {
	s.RegionId = &v
	return s
}

func (s *ReportSyntheticFileUploadedRequest) Validate() error {
	return dara.Validate(s)
}
